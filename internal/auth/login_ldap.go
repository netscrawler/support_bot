package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"unicode/utf8"

	"support_bot/internal/auth/ldap"
	"support_bot/internal/db/sqlcgen"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Константы задают значения и ограничения для login ldap.
const (
	// sourceLDAP — данные для проверки source ldap.
	sourceLDAP = "ldap"
	// roleNone — роль учётной записи без назначенного доступа.
	roleNone = "none"
)

// validLDAPLogin применяет лимит AD-логина в Unicode-символах.
func validLDAPLogin(login string) bool {
	n := utf8.RuneCountInString(login)

	return n > 0 && n <= 256
}

// attemptLDAPOrLocal сохраняет приоритет local и привязывает AD-вход к GUID.
//
//nolint:gocyclo // Ветвления явно сохраняют причины отказа и порядок проверок входа.
func (l *Login) attemptLDAPOrLocal(
	ctx context.Context, q *sqlcgen.Queries, login, password string,
) (Account, string, error) {
	if !validLDAPLogin(login) {
		CheckDummy(password)

		return Account{}, "unknown_login", nil
	}

	// Не держим блокировку строки во время сетевого LDAP-запроса.
	row, err := q.GetAccountByLogin(ctx, login)
	switch {
	case err == nil && row.Source == "local":
		return l.attemptLocal(ctx, q, login, password)
	case err == nil && row.Disabled:
		return Account{ID: row.ID.Bytes}, "disabled", nil
	case err == nil, errors.Is(err, pgx.ErrNoRows):
	default:
		return Account{}, "", fmt.Errorf("get account: %w", err)
	}

	if password == "" {
		return Account{}, "empty_password", nil
	}

	user, err := l.directory.Authenticate(login, password)
	if errors.Is(err, ldap.ErrInvalidCredentials) {
		return Account{}, "bad_password", nil
	}

	if errors.Is(err, ldap.ErrUnavailable) {
		return Account{}, "", ErrLDAPUnavailable
	}

	if err != nil {
		return Account{}, "", fmt.Errorf("authenticate LDAP: %w", err)
	}

	user.Login = NormalizeLogin(user.Login)
	if !validLDAPLogin(user.Login) || user.GUID == uuid.Nil {
		return Account{}, "", errors.New("LDAP returned invalid identity")
	}

	guid := pgtype.UUID{Bytes: user.GUID, Valid: true}
	// The transaction lock closes the gap between lookup and first insert.
	if lockErr := q.LockLDAPGUID(ctx, guid); lockErr != nil {
		return Account{}, "", fmt.Errorf("lock LDAP identity: %w", lockErr)
	}

	existing, err := q.GetLDAPAccountByGUIDForUpdate(ctx, guid)
	newAccount := errors.Is(err, pgx.ErrNoRows)

	if err != nil && !newAccount {
		return Account{}, "", fmt.Errorf("get LDAP account: %w", err)
	}

	// Удалённый GUID нельзя автоматически создать снова.
	if newAccount {
		tombstone, tombstoneErr := q.HasLDAPTombstone(ctx, guid)
		if tombstoneErr != nil {
			return Account{}, "", fmt.Errorf(
				"check LDAP tombstone: %w",
				tombstoneErr,
			)
		}

		if tombstone {
			return Account{}, "tombstone", nil
		}
	} else if existing.Disabled {
		return Account{ID: existing.ID.Bytes}, "disabled", nil
	}

	// Сверяем возвращённый AD-логин с занятыми локальными и LDAP-именами.
	collision, err := q.GetAccountByLoginForUpdate(ctx, user.Login)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Account{}, "", fmt.Errorf("check LDAP login collision: %w", err)
	}

	if err == nil && (newAccount || collision.ID != existing.ID) {
		return Account{}, "login_collision", nil
	}

	groups := user.Groups
	if groups == nil {
		groups = []ldap.Group{}
	}

	groupJSON, err := json.Marshal(groups)
	if err != nil {
		return Account{}, "", fmt.Errorf("marshal AD groups: %w", err)
	}

	now := pgtype.Timestamptz{Time: l.now(), Valid: true}
	// Роль none хранит профиль до L2.3 и не открывает сессию.
	if newAccount {
		id := uuid.New()

		_, err = q.CreateLDAPAccount(ctx, sqlcgen.CreateLDAPAccountParams{
			ID:          pgtype.UUID{Bytes: id, Valid: true},
			Login:       user.Login,
			DisplayName: user.DisplayName,
			Email:       user.Email,
			ObjectGuid:  guid,
			Dn:          &user.DN,
			AdGroups:    groupJSON,
			AdCheckedAt: now,
		})
		if err != nil {
			return Account{}, "", fmt.Errorf("create LDAP account: %w", err)
		}

		return Account{
			ID: id, Login: user.Login, DisplayName: user.DisplayName,
			Email: user.Email, Source: sourceLDAP, Role: roleNone,
		}, reasonNoRole, nil
	}

	if err := q.UpdateLDAPAccount(ctx, sqlcgen.UpdateLDAPAccountParams{
		ID: existing.ID, Login: user.Login, DisplayName: user.DisplayName,
		Email: user.Email, Dn: &user.DN, AdGroups: groupJSON, AdCheckedAt: now,
	}); err != nil {
		return Account{}, "", fmt.Errorf("update LDAP account: %w", err)
	}

	acc := Account{
		ID: existing.ID.Bytes, Login: user.Login, DisplayName: user.DisplayName,
		Email: user.Email, Source: sourceLDAP, Role: existing.Role,
		Permissions: existing.Permissions,
	}
	if existing.Role == roleNone {
		return acc, reasonNoRole, nil
	}

	return acc, "", nil
}
