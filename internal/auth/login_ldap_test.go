package auth

import (
	"errors"
	"testing"
	"time"

	"support_bot/internal/auth/ldap"
	"support_bot/internal/auth/ldap/ldaptest"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"
)

// ldapDirectory готовит каталог с одной проверяемой учёткой.
func ldapDirectory(user ldap.User, password string) *ldaptest.Fake {
	return &ldaptest.Fake{
		ByLogin:   map[string]ldap.User{user.Login: user},
		Passwords: map[string]string{user.Login: password},
	}
}

// expectLDAPGUIDLock фиксирует блокировку до поиска и создания учётки.
func expectLDAPGUIDLock(pool pgxmock.PgxPoolIface, guid uuid.UUID) {
	pool.ExpectExec("select pg_advisory_xact_lock").
		WithArgs(pgtype.UUID{Bytes: guid, Valid: true}).
		WillReturnResult(pgxmock.NewResult("SELECT", 1))
}

// expectLDAPByGUID возвращает существующую учётку с тем же GUID.
func expectLDAPByGUID(pool pgxmock.PgxPoolIface, user ldap.User, id uuid.UUID) {
	expectLDAPGUIDLock(pool, user.GUID)
	pool.ExpectQuery("from accounts where source = 'ldap' and object_guid").
		WithArgs(pgtype.UUID{Bytes: user.GUID, Valid: true}).
		WillReturnRows(pgxmock.NewRows([]string{
			"id", "login", "display_name", "email", "role", "permissions",
			"disabled", "object_guid", "dn", "ad_groups", "ad_checked_at",
		}).AddRow(
			pgtype.UUID{
				Bytes: id,
				Valid: true,
			}, "oldname", "Old Name", "old@example.com",
			"none", []string{}, false, pgtype.UUID{Bytes: user.GUID, Valid: true},
			nil, []byte("[]"), ts(-time.Hour),
		),
		)
}

// TestLDAPLoginCreatesAccountWithoutRole проверяет создание без выдачи сессии.
func TestLDAPLoginCreatesAccountWithoutRole(t *testing.T) {
	l, pool := newLogin(t)
	user := ldap.User{
		GUID:        uuid.New(),
		Login:       "ivanov",
		DisplayName: "Ivan",
		Email:       "i@example.com",
		DN:          "cn=ivanov,dc=example,dc=com",
	}
	directory := ldapDirectory(user, testPW)
	l.SetDirectory(directory)

	pool.ExpectBegin()
	pool.ExpectQuery(selectSQL).
		WithArgs("ivanov").
		WillReturnError(pgx.ErrNoRows)
	expectLDAPGUIDLock(pool, user.GUID)
	pool.ExpectQuery("from accounts where source = 'ldap' and object_guid").
		WithArgs(pgtype.UUID{Bytes: user.GUID, Valid: true}).
		WillReturnError(pgx.ErrNoRows)
	pool.ExpectQuery("from ldap_tombstones where object_guid").
		WithArgs(pgtype.UUID{Bytes: user.GUID, Valid: true}).
		WillReturnRows(pgxmock.NewRows([]string{"exists"}).AddRow(false))
	pool.ExpectQuery(selectSQL).
		WithArgs("ivanov").
		WillReturnError(pgx.ErrNoRows)
	pool.ExpectQuery("insert into accounts").WithArgs(
		pgxmock.AnyArg(), "ivanov", "Ivan", "i@example.com",
		pgtype.UUID{
			Bytes: user.GUID,
			Valid: true,
		}, &user.DN, []byte("[]"), ts(0),
	).
		WillReturnRows(pgxmock.NewRows([]string{"id"}).AddRow(pgtype.UUID{Bytes: uuid.New(), Valid: true}))
	pool.ExpectExec(auditSQL).WithArgs(
		pgxmock.AnyArg(), "ivanov", &testIP, "session", "auth.login",
		"account", "ivanov", "denied", reason("no_role"), "",
	).WillReturnResult(pgxmock.NewResult("INSERT", 1))
	pool.ExpectCommit()

	_, err := l.Check(t.Context(), "ivanov", testPW, testIP)
	require.ErrorIs(t, err, ErrNoRole)
	require.Equal(t, []string{"authenticate:ivanov"}, directory.Calls)
	require.NoError(t, pool.ExpectationsWereMet())
}

// TestLDAPLoginRenameKeepsIdentity сохраняет ID при смене логина в AD.
func TestLDAPLoginRenameKeepsIdentity(t *testing.T) {
	l, pool := newLogin(t)
	id := uuid.New()
	user := ldap.User{
		GUID:        uuid.New(),
		Login:       "newname",
		DisplayName: "New Name",
		Email:       "new@example.com",
		DN:          "cn=new,dc=example,dc=com",
	}
	directory := ldapDirectory(user, testPW)
	l.SetDirectory(directory)

	pool.ExpectBegin()
	pool.ExpectQuery(selectSQL).
		WithArgs("newname").
		WillReturnError(pgx.ErrNoRows)
	expectLDAPByGUID(pool, user, id)
	pool.ExpectQuery(selectSQL).
		WithArgs("newname").
		WillReturnError(pgx.ErrNoRows)
	pool.ExpectExec("update accounts").
		WithArgs(pgtype.UUID{Bytes: id, Valid: true}, "newname", "New Name",
			"new@example.com", &user.DN, []byte("[]"), ts(0)).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	expectAudit(pool, id, "newname", "denied", reason("no_role"))
	pool.ExpectCommit()

	_, err := l.Check(t.Context(), "newname", testPW, testIP)
	require.ErrorIs(t, err, ErrNoRole)
	require.NoError(t, pool.ExpectationsWereMet())
}

// TestLDAPLoginLocalPriority запрещает обращение к AD для локальной учётки.
func TestLDAPLoginLocalPriority(t *testing.T) {
	l, pool := newLogin(t)
	directory := &ldaptest.Fake{AuthError: errors.New("must not call LDAP")}
	l.SetDirectory(directory)

	id := uuid.New()

	pool.ExpectBegin()
	pool.ExpectQuery("select id, source, disabled from accounts").
		WithArgs("ivanov").
		WillReturnRows(pgxmock.NewRows([]string{"id", "source", "disabled"}).
			AddRow(pgtype.UUID{Bytes: id, Valid: true}, "local", false))
	acct{id: id, source: "local"}.expectSelect(pool, "ivanov")
	pool.ExpectExec(okSQL).WithArgs(pgtype.UUID{Bytes: id, Valid: true}, ts(0)).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	expectAudit(pool, id, "ivanov", "success", []byte("{}"))
	pool.ExpectCommit()

	got, err := l.Check(t.Context(), "ivanov", testPW, testIP)
	require.NoError(t, err)
	require.Equal(t, id, got.ID)
	require.Empty(t, directory.Calls)
	require.NoError(t, pool.ExpectationsWereMet())
}

// TestLDAPLoginCollision проверяет отказ без слияния двух идентичностей.
func TestLDAPLoginCollision(t *testing.T) {
	l, pool := newLogin(t)
	user := ldap.User{
		GUID:  uuid.New(),
		Login: "ivanov",
		DN:    "cn=ivanov,dc=example,dc=com",
	}
	directory := &ldaptest.Fake{
		ByLogin:   map[string]ldap.User{"alias": user},
		Passwords: map[string]string{"alias": testPW},
	}
	l.SetDirectory(directory)

	localID := uuid.New()

	pool.ExpectBegin()
	pool.ExpectQuery(selectSQL).WithArgs("alias").WillReturnError(pgx.ErrNoRows)
	expectLDAPGUIDLock(pool, user.GUID)
	pool.ExpectQuery("from accounts where source = 'ldap' and object_guid").
		WithArgs(pgtype.UUID{Bytes: user.GUID, Valid: true}).
		WillReturnError(pgx.ErrNoRows)
	pool.ExpectQuery("from ldap_tombstones where object_guid").
		WithArgs(pgtype.UUID{Bytes: user.GUID, Valid: true}).
		WillReturnRows(pgxmock.NewRows([]string{"exists"}).AddRow(false))
	acct{id: localID, source: "local"}.expectSelect(pool, "ivanov")
	expectAudit(pool, uuid.Nil, "alias", "denied", reason("login_collision"))
	pool.ExpectCommit()

	_, err := l.Check(t.Context(), "alias", testPW, testIP)
	require.ErrorIs(t, err, ErrInvalidCredentials)
	require.NoError(t, pool.ExpectationsWereMet())
}

// TestLDAPLoginUnavailable сохраняет БД без изменений при отказе AD.
func TestLDAPLoginUnavailable(t *testing.T) {
	l, pool := newLogin(t)
	directory := &ldaptest.Fake{AuthError: ldap.ErrUnavailable}
	l.SetDirectory(directory)
	pool.ExpectBegin()
	pool.ExpectQuery(selectSQL).
		WithArgs("ivanov").
		WillReturnError(pgx.ErrNoRows)
	pool.ExpectRollback()

	_, err := l.Check(t.Context(), "ivanov", testPW, testIP)
	require.ErrorIs(t, err, ErrLDAPUnavailable)
	require.NoError(t, pool.ExpectationsWereMet())
}

// TestLDAPLoginWrongLocalPasswordDoesNotFallback запрещает обход локального пароля.
func TestLDAPLoginWrongLocalPasswordDoesNotFallback(t *testing.T) {
	l, pool := newLogin(t)
	directory := &ldaptest.Fake{ByLogin: map[string]ldap.User{
		"ivanov": {GUID: uuid.New(), Login: "ivanov"},
	}, Passwords: map[string]string{"ivanov": "wrong"}}
	l.SetDirectory(directory)

	id := uuid.New()

	pool.ExpectBegin()
	pool.ExpectQuery("select id, source, disabled from accounts").
		WithArgs("ivanov").
		WillReturnRows(pgxmock.NewRows([]string{"id", "source", "disabled"}).
			AddRow(pgtype.UUID{Bytes: id, Valid: true}, "local", false))
	acct{id: id, source: "local"}.expectSelect(pool, "ivanov")
	pool.ExpectExec(failSQL).WithArgs(
		pgtype.UUID{Bytes: id, Valid: true}, int32(1), pgtype.Timestamptz{},
	).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	expectAudit(pool, id, "ivanov", "denied", reason("bad_password"))
	pool.ExpectCommit()

	_, err := l.Check(t.Context(), "ivanov", "wrong", testIP)
	require.ErrorIs(t, err, ErrInvalidCredentials)
	require.Empty(t, directory.Calls)
	require.NoError(t, pool.ExpectationsWereMet())
}

// TestLDAPTombstoneBlocksUntilAdminRemovesIt проверяет явное восстановление доступа.
func TestLDAPTombstoneBlocksUntilAdminRemovesIt(t *testing.T) {
	l, pool := newLogin(t)
	user := ldap.User{
		GUID:  uuid.New(),
		Login: "ivanov",
		DN:    "cn=ivanov,dc=example,dc=com",
	}
	directory := ldapDirectory(user, testPW)
	l.SetDirectory(directory)

	admin := NewAdmin(pool)
	tombstoneID := uuid.New()
	guid := pgtype.UUID{Bytes: user.GUID, Valid: true}

	pool.ExpectBegin()
	pool.ExpectQuery(selectSQL).
		WithArgs("ivanov").
		WillReturnError(pgx.ErrNoRows)
	expectLDAPGUIDLock(pool, user.GUID)
	pool.ExpectQuery("from accounts where source = 'ldap' and object_guid").
		WithArgs(guid).WillReturnError(pgx.ErrNoRows)
	pool.ExpectQuery("from ldap_tombstones where object_guid").
		WithArgs(guid).
		WillReturnRows(pgxmock.NewRows([]string{"exists"}).AddRow(true))
	expectAudit(pool, uuid.Nil, "ivanov", "denied", reason("tombstone"))
	pool.ExpectCommit()

	_, err := l.Check(t.Context(), "ivanov", testPW, testIP)
	require.ErrorIs(t, err, ErrInvalidCredentials)

	pool.ExpectBegin()
	pool.ExpectExec("delete from ldap_tombstones where id").
		WithArgs(pgtype.UUID{Bytes: tombstoneID, Valid: true}).
		WillReturnResult(pgxmock.NewResult("DELETE", 1))
	pool.ExpectExec(auditSQL).WithArgs(
		pgxmock.AnyArg(), pgxmock.AnyArg(), pgxmock.AnyArg(), pgxmock.AnyArg(),
		"ldap_tombstone.delete", "ldap_tombstone", tombstoneID.String(),
		"success", []byte("{}"), "",
	).WillReturnResult(pgxmock.NewResult("INSERT", 1))
	pool.ExpectCommit()
	require.NoError(t, admin.DeleteLDAPTombstone(adminCtx(), tombstoneID))

	pool.ExpectBegin()
	pool.ExpectQuery(selectSQL).
		WithArgs("ivanov").
		WillReturnError(pgx.ErrNoRows)
	expectLDAPGUIDLock(pool, user.GUID)
	pool.ExpectQuery("from accounts where source = 'ldap' and object_guid").
		WithArgs(guid).WillReturnError(pgx.ErrNoRows)
	pool.ExpectQuery("from ldap_tombstones where object_guid").
		WithArgs(guid).
		WillReturnRows(pgxmock.NewRows([]string{"exists"}).AddRow(false))
	pool.ExpectQuery(selectSQL).
		WithArgs("ivanov").
		WillReturnError(pgx.ErrNoRows)
	pool.ExpectQuery("insert into accounts").WithArgs(
		pgxmock.AnyArg(),
		"ivanov", "", "", guid, &user.DN, []byte("[]"), pgxmock.AnyArg(),
	).
		WillReturnRows(pgxmock.NewRows([]string{"id"}).
			AddRow(pgtype.UUID{Bytes: uuid.New(), Valid: true}))
	pool.ExpectExec(auditSQL).WithArgs(
		pgxmock.AnyArg(), "ivanov", &testIP, "session", "auth.login",
		"account", "ivanov", "denied", reason("no_role"), "",
	).WillReturnResult(pgxmock.NewResult("INSERT", 1))
	pool.ExpectCommit()

	_, err = l.Check(t.Context(), "ivanov", testPW, testIP)
	require.ErrorIs(t, err, ErrNoRole)
	require.NoError(t, pool.ExpectationsWereMet())
}

// TestAdminDeleteLDAPAccountCreatesTombstoneInTransaction проверяет атомарность удаления.
func TestAdminDeleteLDAPAccountCreatesTombstoneInTransaction(t *testing.T) {
	admin, pool := newAdmin(t)
	guid := pgtype.UUID{Bytes: uuid.New(), Valid: true}

	expectLockAcc(pool, pwTarget)
	pool.ExpectQuery(getByIDSQL).WithArgs(pgxmock.AnyArg()).WillReturnRows(
		accRow(pwTarget, "ivanov", "ldap", "none", []string{}),
	)
	pool.ExpectQuery("select object_guid, login from accounts").
		WithArgs(pgID(pwTarget)).
		WillReturnRows(pgxmock.NewRows([]string{"object_guid", "login"}).AddRow(guid, "ivanov"))
	pool.ExpectExec("insert into ldap_tombstones").WithArgs(
		pgxmock.AnyArg(), guid, "ivanov", pgID(pwAdmin),
	).WillReturnResult(pgxmock.NewResult("INSERT", 1))
	pool.ExpectExec(delAccSQL).WithArgs(pgID(pwTarget)).
		WillReturnResult(pgxmock.NewResult("DELETE", 1))
	pool.ExpectExec(auditSQL).WithArgs(
		pgID(pwAdmin), "admin", &testIP, "session", "account.delete", "account",
		"ivanov", "success",
		details{
			"login":        "ivanov",
			"source":       "ldap",
			"role":         "none",
			"public_links": 0,
		},
		"",
	).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	pool.ExpectCommit()
	require.NoError(t, admin.Delete(adminCtx(), pwAdmin, pwTarget))
	require.NoError(t, pool.ExpectationsWereMet())
}
