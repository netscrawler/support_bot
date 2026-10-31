package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"unicode/utf8"

	"support_bot/internal/auth"
	"support_bot/internal/pkg/httplib"

	"github.com/google/uuid"
)

const (
	maxTokenName    = 100
	maxTokenTTL     = 365
	defaultTokenTTL = 90
)

type createTokenRequest struct {
	Name    string `json:"name"`
	TTLDays *int   `json:"ttl_days"`
}

type tokenInfo struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Prefix     string  `json:"prefix"`
	CreatedAt  string  `json:"created_at"`
	ExpiresAt  string  `json:"expires_at"`
	LastUsedAt *string `json:"last_used_at"`
}

type createdToken struct {
	tokenInfo

	Token string `json:"token"`
}

// CreateToken выпускает API-токен; значение возвращается только здесь и не логируется.
func (h *AuthHandler) CreateToken(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		httplib.ErrUnauthorized.WriteCtx(w, r)

		return
	}

	req, herr := httplib.Decode[createTokenRequest](r, h.maxBody)
	if herr != nil {
		herr.WriteCtx(w, r)

		return
	}

	ttl := defaultTokenTTL
	if req.TTLDays != nil {
		ttl = *req.TTLDays
	}

	var fields []httplib.FieldError

	if n := utf8.RuneCountInString(req.Name); n < 1 || n > maxTokenName {
		fields = append(fields, httplib.FieldError{
			Field: "name", Code: "length",
			Message: "name must be 1 to 100 characters",
		})
	}

	if ttl < 1 || ttl > maxTokenTTL {
		fields = append(fields, httplib.FieldError{
			Field: "ttl_days", Code: "out_of_range",
			Message: "ttl_days must be 1 to 365",
		})
	}

	if len(fields) > 0 {
		e := httplib.NewHTTPError(
			http.StatusUnprocessableEntity, "validation_failed",
			"request validation failed",
		)

		e.Fields = fields
		e.WriteCtx(w, r)

		return
	}

	t, err := h.sessions.CreateToken(ctx, p.AccountID, req.Name, ttl)
	if errors.Is(err, auth.ErrCredentialLimit) {
		httplib.NewHTTPError(
			http.StatusConflict, "credential_limit",
			"api token limit reached",
		).WriteCtx(w, r)

		return
	}

	if err != nil {
		h.log.ErrorContext(ctx, "create api token", slog.Any("error", err))
		httplib.ErrInternal.WriteCtx(w, r)

		return
	}

	if err := httplib.RespondJSON(w, http.StatusCreated, createdToken{
		Token: t.Token,
		ID:    t.ID.String(), Name: t.Name, Prefix: t.Prefix,
		CreatedAt: t.CreatedAt.UTC().Format(sessionTimeFormat),
		ExpiresAt: t.ExpiresAt.UTC().Format(sessionTimeFormat),
	}); err != nil {
		h.log.WarnContext(ctx, "write token response", slog.Any("error", err))
	}
}

// ListTokens возвращает действующие токены текущей учётки без значений.
func (h *AuthHandler) ListTokens(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		httplib.ErrUnauthorized.WriteCtx(w, r)

		return
	}

	rows, err := h.sessions.ListTokens(ctx, p.AccountID)
	if err != nil {
		h.log.ErrorContext(ctx, "list api tokens", slog.Any("error", err))
		httplib.ErrInternal.WriteCtx(w, r)

		return
	}

	items := make([]tokenInfo, 0, len(rows))

	for _, row := range rows {
		it := tokenInfo{
			ID:        uuid.UUID(row.ID.Bytes).String(),
			Name:      row.Name,
			Prefix:    row.Prefix,
			CreatedAt: row.CreatedAt.Time.UTC().Format(sessionTimeFormat),
			ExpiresAt: row.ExpiresAt.Time.UTC().Format(sessionTimeFormat),
		}

		if row.LastUsedAt.Valid {
			used := row.LastUsedAt.Time.UTC().Format(sessionTimeFormat)

			it.LastUsedAt = &used
		}

		items = append(items, it)
	}

	if err := httplib.RespondJSON(
		w, http.StatusOK, httplib.NewList(items, len(items)),
	); err != nil {
		h.log.WarnContext(ctx, "write tokens response", slog.Any("error", err))
	}
}

// RevokeToken отзывает токен текущей учётки; чужой или неизвестный — 404.
func (h *AuthHandler) RevokeToken(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		httplib.ErrUnauthorized.WriteCtx(w, r)

		return
	}

	id, err := uuid.Parse(r.PathValue("token_id"))
	if err != nil {
		httplib.ErrNotFound.WriteCtx(w, r)

		return
	}

	found, err := h.sessions.RevokeToken(ctx, p.AccountID, id)
	if err != nil {
		h.log.ErrorContext(ctx, "revoke api token", slog.Any("error", err))
		httplib.ErrInternal.WriteCtx(w, r)

		return
	}

	if !found {
		httplib.ErrNotFound.WriteCtx(w, r)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
