package handlers

import (
	"log/slog"
	"net/http"

	"support_bot/internal/auth"
	"support_bot/internal/pkg/httplib"

	"github.com/google/uuid"
)

const (
	sessionTimeFormat = "2006-01-02T15:04:05.000Z07:00"
)

type sessionInfo struct {
	ID            string  `json:"id"`
	CreatedAt     string  `json:"created_at"`
	LastRequestAt string  `json:"last_request_at"`
	IP            *string `json:"ip"`
	UserAgent     string  `json:"user_agent"`
	Current       bool    `json:"current"`
}

// Logout удаляет текущую сессию. Без действующей сессии только очищает cookie.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	c, err := r.Cookie(auth.CookieName)
	if err != nil || c.Value == "" {
		h.noContent(w)

		return
	}

	p, ok, err := h.sessions.Lookup(ctx, c.Value)
	if err != nil {
		h.log.ErrorContext(ctx, "lookup session", slog.Any("error", err))
		httplib.ErrInternal.WriteCtx(w, r)

		return
	}

	if !ok {
		h.noContent(w)

		return
	}

	if !auth.CheckCSRF(r, p, h.origin) {
		auth.ErrCSRF.WriteCtx(w, r)

		return
	}

	if _, err := h.sessions.Delete(
		auth.WithSession(
			r,
			p,
			h.trusted,
		),
		p.AccountID,
		p.SessionID,
		"auth.logout",
	); err != nil {
		h.log.ErrorContext(ctx, "delete session", slog.Any("error", err))
		httplib.ErrInternal.WriteCtx(w, r)

		return
	}

	h.noContent(w)
}

func (h *AuthHandler) noContent(w http.ResponseWriter) {
	http.SetCookie(w, h.sessions.ClearCookie())
	w.WriteHeader(http.StatusNoContent)
}

// Me возвращает профиль текущей учётки.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		httplib.ErrUnauthorized.WriteCtx(w, r)

		return
	}

	if err := httplib.RespondJSON(
		w,
		http.StatusOK,
		newMeResponse(p),
	); err != nil {
		h.log.WarnContext(
			r.Context(),
			"write me response",
			slog.Any("error", err),
		)
	}
}

// ListSessions возвращает сессии текущей учётки.
func (h *AuthHandler) ListSessions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		httplib.ErrUnauthorized.WriteCtx(w, r)

		return
	}

	rows, err := h.sessions.List(ctx, p.AccountID)
	if err != nil {
		h.log.ErrorContext(ctx, "list sessions", slog.Any("error", err))
		httplib.ErrInternal.WriteCtx(w, r)

		return
	}

	items := make([]sessionInfo, 0, len(rows))

	for _, row := range rows {
		it := sessionInfo{
			ID:        uuid.UUID(row.ID.Bytes).String(),
			CreatedAt: row.CreatedAt.Time.UTC().Format(sessionTimeFormat),
			LastRequestAt: row.LastRequestAt.Time.UTC().
				Format(sessionTimeFormat),
			UserAgent: row.UserAgent,
			Current:   row.ID.Bytes == p.SessionID,
		}

		if row.Ip != nil {
			ip := row.Ip.String()

			it.IP = &ip
		}

		items = append(items, it)
	}

	if err := httplib.RespondJSON(
		w, http.StatusOK, httplib.NewList(items, len(items)),
	); err != nil {
		h.log.WarnContext(
			ctx,
			"write sessions response",
			slog.Any("error", err),
		)
	}
}

// DeleteSession завершает сессию текущей учётки; чужая или неизвестная — 404.
func (h *AuthHandler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		httplib.ErrUnauthorized.WriteCtx(w, r)

		return
	}

	id, err := uuid.Parse(r.PathValue("session_id"))
	if err != nil {
		httplib.ErrNotFound.WriteCtx(w, r)

		return
	}

	deleted, err := h.sessions.Delete(ctx, p.AccountID, id, "session.delete")
	if err != nil {
		h.log.ErrorContext(ctx, "delete session", slog.Any("error", err))
		httplib.ErrInternal.WriteCtx(w, r)

		return
	}

	if !deleted {
		httplib.ErrNotFound.WriteCtx(w, r)

		return
	}

	if id == p.SessionID {
		http.SetCookie(w, h.sessions.ClearCookie())
	}

	w.WriteHeader(http.StatusNoContent)
}
