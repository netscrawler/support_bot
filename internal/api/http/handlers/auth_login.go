package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"net/netip"

	"support_bot/internal/audit"
	"support_bot/internal/auth"
	"support_bot/internal/pkg/httplib"
)

// AuthHandler обслуживает маршруты /api/v1/auth.
type AuthHandler struct {
	login    *auth.Login
	sessions *auth.Sessions
	trusted  []netip.Prefix
	origin   string
	maxBody  int64
	log      *slog.Logger
}

func NewAuthHandler(
	login *auth.Login,
	sessions *auth.Sessions,
	trusted []netip.Prefix,
	publicOrigin string,
	maxBody int64,
	log *slog.Logger,
) *AuthHandler {
	return &AuthHandler{
		login:    login,
		sessions: sessions,
		trusted:  trusted,
		origin:   publicOrigin,
		maxBody:  maxBody,
		log:      log,
	}
}

type loginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// meResponse — профиль текущей учётки.
type meResponse struct {
	ID                 string   `json:"id"`
	Login              string   `json:"login"`
	DisplayName        string   `json:"display_name"`
	Email              string   `json:"email"`
	Source             string   `json:"source"`
	Role               string   `json:"role"`
	Permissions        []string `json:"permissions"`
	Groups             []string `json:"groups"`
	TelegramLinked     bool     `json:"telegram_linked"`
	CSRFToken          *string  `json:"csrf_token"`
	MustChangePassword bool     `json:"must_change_password"`
}

func newMeResponse(p auth.Principal) meResponse {
	var csrf *string

	if p.Method != audit.MethodToken {
		csrf = &p.CSRFToken
	}

	return meResponse{
		ID: p.AccountID.String(), Login: p.Login, DisplayName: p.DisplayName,
		Email: p.Email, Source: p.Source, Role: p.Role,
		Permissions: p.Permissions, Groups: []string{},
		CSRFToken: csrf, MustChangePassword: p.MustChangePassword,
	}
}

// Login проверяет учётные данные и открывает сессию (cookie + CSRF-токен в теле).
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "" {
		httplib.NewHTTPError(
			http.StatusBadRequest, "unsupported_auth_method",
			"login does not accept Authorization header",
		).WriteCtx(w, r)

		return
	}

	req, herr := httplib.Decode[loginRequest](r, h.maxBody)
	if herr != nil {
		herr.WriteCtx(w, r)

		return
	}

	ctx := r.Context()
	ip := auth.ClientIP(r, h.trusted)

	acc, err := h.login.Check(ctx, req.Login, req.Password, ip)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		httplib.NewHTTPError(
			http.StatusUnauthorized, "invalid_credentials",
			"invalid login or password",
		).WriteCtx(w, r)

		return
	}

	if err != nil {
		h.log.ErrorContext(ctx, "check credentials", slog.Any("error", err))
		httplib.ErrInternal.WriteCtx(w, r)

		return
	}

	var presented string

	if c, cerr := r.Cookie(auth.CookieName); cerr == nil {
		presented = c.Value
	}

	token, csrf, err := h.sessions.Create(
		ctx,
		acc,
		presented,
		ip,
		r.UserAgent(),
	)
	if err != nil {
		h.log.ErrorContext(ctx, "create session", slog.Any("error", err))
		httplib.ErrInternal.WriteCtx(w, r)

		return
	}

	http.SetCookie(w, h.sessions.Cookie(token))

	if err := httplib.RespondJSON(
		w,
		http.StatusOK,
		newMeResponse(auth.Principal{
			AccountID:   acc.ID,
			Login:       acc.Login,
			DisplayName: acc.DisplayName,
			Email:       acc.Email,
			Source:      acc.Source,
			Role:        acc.Role,
			Permissions: auth.EffectivePermissions(
				acc.Role,
				acc.Permissions,
			),
			MustChangePassword: acc.MustChangePassword,
			CSRFToken:          csrf,
		}),
	); err != nil {
		h.log.WarnContext(ctx, "write login response", slog.Any("error", err))
	}
}
