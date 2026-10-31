package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"support_bot/internal/audit"
	"support_bot/internal/db/sqlcgen"
	"support_bot/internal/pkg/httplib"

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

// EffectivePermissions — права роли: admin имеет все, editor — выданные, остальные — никаких.
// Всегда не nil: в JSON получается [].
func EffectivePermissions(role string, stored []string) []string {
	switch role {
	case "admin":
		return []string{"manage_delivery", "publish_reports"}
	case "editor":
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

// WithSession кладёт в контекст запроса Principal и audit.Actor.
func WithSession(
	r *http.Request,
	p Principal,
	trusted []netip.Prefix,
) context.Context {
	return audit.WithActor(WithPrincipal(r.Context(), p), audit.Actor{
		ID: p.AccountID, Login: p.Login, IP: ClientIP(r, trusted),
		Method: p.Method,
	})
}

var errAmbiguousAuth = httplib.NewHTTPError(
	http.StatusBadRequest, "ambiguous_auth",
	"use either session cookie or bearer token",
)

// bearerToken достаёт токен из "Authorization: Bearer <token>"; схема без учёта регистра.
func bearerToken(h string) (string, bool) {
	scheme, tok, ok := strings.Cut(h, " ")

	return tok, ok && strings.EqualFold(scheme, "Bearer") && tok != ""
}

// Authenticate пускает запрос с действующей сессией или API-токеном и кладёт в контекст Principal и audit.Actor.
func (s *Sessions) Authenticate(
	trusted []netip.Prefix,
	log *slog.Logger,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(CookieName)
			hasCookie := err == nil && c.Value != ""

			if h := r.Header.Get("Authorization"); h != "" {
				if hasCookie {
					errAmbiguousAuth.WriteCtx(w, r)

					return
				}

				s.authToken(w, r, h, trusted, log, next)

				return
			}

			if !hasCookie {
				httplib.ErrUnauthorized.WriteCtx(w, r)

				return
			}

			p, ok, err := s.Lookup(r.Context(), c.Value)
			if err != nil {
				log.ErrorContext(
					r.Context(),
					"lookup session",
					slog.Any("error", err),
				)
				httplib.ErrInternal.WriteCtx(w, r)

				return
			}

			if !ok {
				httplib.ErrUnauthorized.WriteCtx(w, r)

				return
			}

			next.ServeHTTP(w, r.WithContext(WithSession(r, p, trusted)))
		})
	}
}

// authToken — ветка Authenticate для заголовка Authorization (значение токена не логируется).
func (s *Sessions) authToken(
	w http.ResponseWriter,
	r *http.Request,
	header string,
	trusted []netip.Prefix,
	log *slog.Logger,
	next http.Handler,
) {
	tok, ok := bearerToken(header)
	if !ok {
		httplib.ErrUnauthorized.WriteCtx(w, r)

		return
	}

	p, ok, err := s.LookupToken(r.Context(), tok)
	if err != nil {
		log.ErrorContext(
			r.Context(),
			"lookup api token",
			slog.Any("error", err),
		)
		httplib.ErrInternal.WriteCtx(w, r)

		return
	}

	if !ok {
		httplib.ErrUnauthorized.WriteCtx(w, r)

		return
	}

	next.ServeHTTP(w, r.WithContext(WithSession(r, p, trusted)))
}
