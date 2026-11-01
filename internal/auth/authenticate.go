package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"support_bot/internal/audit"
	"support_bot/internal/db/sqlcgen"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// touchInterval — как часто обновляется last_request_at.
const (
	touchInterval = time.Minute
)

// Principal — аутентифицированная учётка запроса.
type Principal struct {
	SessionID, TokenID, AccountID           uuid.UUID
	Login, DisplayName, Email, Source, Role string
	Permissions                             []string
	MustChangePassword                      bool
	CSRFToken                               string
	Method                                  audit.Method // session | token
}

type principalKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)

	return p, ok
}

// EffectivePermissions — права роли: admin имеет оба полномочия (LK-ROLE-05),
// editor — выданные, остальные — никаких. Всегда не nil: в JSON получается [].
func EffectivePermissions(role string, stored []string) []string {
	switch role {
	case RoleAdmin:
		return []string{string(PermManageDelivery), string(PermPublishReports)}
	case RoleEditor:
		return append([]string{}, stored...)
	default:
		return []string{}
	}
}

// Lookup находит действующую сессию по токену из cookie. false — сессии нет,
// она истекла или учётка отключена; ошибка — только сбой БД.
func (s *Sessions) Lookup(
	ctx context.Context,
	token string,
) (Principal, bool, error) {
	q := sqlcgen.New(s.pool)

	row, err := q.GetSessionByToken(ctx, HashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, false, nil
	}

	if err != nil {
		return Principal{}, false, fmt.Errorf("get session: %w", err)
	}

	now := s.now()
	idle := now.Sub(row.LastRequestAt.Time)

	if row.Disabled || idle >= IdleTimeout ||
		now.Sub(row.CreatedAt.Time) >= AbsoluteTimeout {
		return Principal{}, false, nil
	}

	// Раз в минуту, чтобы не писать в БД на каждый запрос.
	if idle >= touchInterval {
		if err := q.TouchSession(ctx, sqlcgen.TouchSessionParams{
			ID:            row.ID,
			LastRequestAt: pgtype.Timestamptz{Time: now, Valid: true},
		}); err != nil {
			slog.ErrorContext(ctx, "touch session", slog.Any("error", err))
		}
	}

	return Principal{
		Method:             audit.MethodSession,
		SessionID:          row.ID.Bytes,
		AccountID:          row.AccountID.Bytes,
		Login:              row.Login,
		DisplayName:        row.DisplayName,
		Email:              row.Email,
		Source:             row.Source,
		Role:               row.Role,
		Permissions:        EffectivePermissions(row.Role, row.Permissions),
		MustChangePassword: row.MustChangePassword,
		CSRFToken:          row.CsrfToken,
	}, true, nil
}
