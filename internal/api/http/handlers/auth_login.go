package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"net/netip"

	"support_bot/internal/auth"
	"support_bot/internal/pkg/httplib"
)

// AuthHandler обслуживает маршруты /api/v1/auth.
type AuthHandler struct {
	login   *auth.Login
	trusted []netip.Prefix
	maxBody int64
	log     *slog.Logger
}

func NewAuthHandler(
	login *auth.Login,
	trusted []netip.Prefix,
	maxBody int64,
	log *slog.Logger,
) *AuthHandler {
	return &AuthHandler{
		login:   login,
		trusted: trusted,
		maxBody: maxBody,
		log:     log,
	}
}

type loginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// Login проверяет учётные данные; сессия выдаётся в следующем изменении.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	req, herr := httplib.Decode[loginRequest](r, h.maxBody)
	if herr != nil {
		herr.WriteCtx(w, r)

		return
	}

	ctx := r.Context()

	_, err := h.login.Check(
		ctx, req.Login, req.Password, auth.ClientIP(r, h.trusted),
	)

	switch {
	case errors.Is(err, auth.ErrInvalidCredentials):
		httplib.NewHTTPError(
			http.StatusUnauthorized, "invalid_credentials",
			"invalid login or password",
		).WriteCtx(w, r)

	case err != nil:
		h.log.ErrorContext(ctx, "check credentials", slog.Any("error", err))
		httplib.ErrInternal.WriteCtx(w, r)

	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
