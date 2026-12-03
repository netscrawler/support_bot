package auth

import (
	"context"
	"fmt"
	"time"

	"support_bot/internal/db/sqlcgen"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Revoker отзывает выданные учётке доступы при отключении, удалении и потере
// эффективного полномочия публикации. Методы вызываются внутри транзакции
// изменения учётки — q это запросы той же транзакции; accountID — uuid.UUID
// учётки (реализации конвертируют его в pgtype.UUID для запросов sqlc).
// Количества отозванного идут в детали события аудита под ключами "sessions",
// "api_tokens", "link_codes" и "public_links" — как в password.change/reset.
type Revoker interface {
	// RevokeAccountCredentials отзывает сессии, API-токены и коды привязки.
	RevokeAccountCredentials(
		ctx context.Context, q *sqlcgen.Queries, accountID uuid.UUID,
	) (sessions, tokens, codes int, err error)

	// RevokePublicLinks отзывает публичные ссылки учётки.
	RevokePublicLinks(
		ctx context.Context, q *sqlcgen.Queries, accountID uuid.UUID,
	) (int, error)
}

// PublicLinkRevoker отзывает публичные ссылки учётки в транзакции q;
// реализация появляется в L7.7, до этого зависимость nil и шаг отзыва
// пропускается.
type PublicLinkRevoker interface {
	RevokeAccountLinks(
		ctx context.Context, q *sqlcgen.Queries, accountID uuid.UUID,
	) (int, error)
}

// CredentialRevoker — Revoker по умолчанию: сессии и API-токены отзывает
// запросами текущей транзакции, коды привязки — через LinkCodes (L3.1),
// публичные ссылки — через PublicLinks (L7.7); nil-зависимость — шаг
// пропускается.
type CredentialRevoker struct {
	// now — источник текущего времени.
	now func() time.Time
	// LinkCodes отзывает коды привязки Telegram учётки.
	LinkCodes LinkCodeRevoker

	// PublicLinks отзывает публичные ссылки учётки.
	PublicLinks PublicLinkRevoker
}

// NewCredentialRevoker создаёт Revoker по умолчанию; now — источник времени
// для метки отзыва API-токенов.
func NewCredentialRevoker(now func() time.Time) *CredentialRevoker {
	return &CredentialRevoker{now: now}
}

// RevokeAccountCredentials отзывает сессии, API-токены и коды привязки
// учётки (общая с Sessions логика отзыва credentials).
func (r *CredentialRevoker) RevokeAccountCredentials(
	ctx context.Context,
	q *sqlcgen.Queries,
	accountID uuid.UUID,
) (sessions, tokens, codes int, err error) {
	return revokeAccountCredentials(
		ctx, q, pgtype.UUID{Bytes: accountID, Valid: true}, r.now, r.LinkCodes,
	)
}

// RevokePublicLinks отзывает публичные ссылки учётки; PublicLinks nil — no-op.
func (r *CredentialRevoker) RevokePublicLinks(
	ctx context.Context,
	q *sqlcgen.Queries,
	accountID uuid.UUID,
) (int, error) {
	if r.PublicLinks == nil {
		return 0, nil
	}

	return r.PublicLinks.RevokeAccountLinks(ctx, q, accountID)
}

// revokeAccountCredentials — общая логика отзыва сессий, API-токенов и кодов
// привязки учётки: Sessions зовёт её при смене/сбросе пароля, CredentialRevoker
// — при отключении учётки. accID — pgtype.UUID учётки (запросы sqlc принимают
// его напрямую); now — источник метки отзыва токенов; linkCodes nil — коды
// привязки не отзываются (реализация L3.1). Количества отозванного — для
// деталей события аудита.
func revokeAccountCredentials(
	ctx context.Context,
	q *sqlcgen.Queries,
	accID pgtype.UUID,
	now func() time.Time,
	linkCodes LinkCodeRevoker,
) (sessions, tokens, codes int, err error) {
	n, err := q.DeleteAccountSessions(ctx, accID)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("delete account sessions: %w", err)
	}

	sessions = int(n)

	t, err := q.RevokeAllAPITokens(ctx, sqlcgen.RevokeAllAPITokensParams{
		AccountID: accID,
		RevokedAt: pgtype.Timestamptz{Time: now(), Valid: true},
	})
	if err != nil {
		return 0, 0, 0, fmt.Errorf("revoke api tokens: %w", err)
	}

	tokens = int(t)

	if linkCodes != nil {
		if codes, err = linkCodes.RevokeAccountCodes(
			ctx, uuid.UUID(accID.Bytes),
		); err != nil {
			return 0, 0, 0, fmt.Errorf("revoke link codes: %w", err)
		}
	}

	return sessions, tokens, codes, nil
}
