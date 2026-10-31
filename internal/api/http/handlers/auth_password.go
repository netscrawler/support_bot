package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"support_bot/internal/audit"
	"support_bot/internal/auth"
	"support_bot/internal/models"
	"support_bot/internal/pkg/httplib"

	"github.com/google/uuid"
)

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type resetPasswordRequest struct {
	NewPassword string `json:"new_password"`
}

// invalidNewPassword — 422 с полем new_password; границы пароля из ТЗ.
func invalidNewPassword() *httplib.HTTPError {
	e := httplib.NewHTTPError(
		http.StatusUnprocessableEntity,
		"validation_failed",
		"request validation failed",
	)

	e.Fields = []httplib.FieldError{
		{
			Field:   "new_password",
			Code:    "length",
			Message: "new_password must be 12 to 128 characters and at most 512 bytes",
		},
	}

	return e
}

// ChangePassword меняет пароль текущей учётки. Только по сессии: текущая
// сессия заменяется новой (новая cookie и CSRF), остальные завершаются.
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		httplib.ErrUnauthorized.WriteCtx(w, r)

		return
	}

	if p.Method != audit.MethodSession {
		auth.ErrSessionRequired.WriteCtx(w, r)

		return
	}

	req, herr := httplib.Decode[changePasswordRequest](r, h.maxBody)
	if herr != nil {
		herr.WriteCtx(w, r)

		return
	}

	acc, token, csrf, err := h.sessions.ChangePassword(
		ctx,
		p.AccountID,
		req.CurrentPassword,
		req.NewPassword,
		auth.ClientIP(r, h.trusted),
		r.UserAgent(),
	)
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials):
		httplib.NewHTTPError(
			http.StatusUnauthorized, "invalid_credentials",
			"invalid current password",
		).WriteCtx(w, r)

		return

	case errors.Is(err, auth.ErrPasswordTooShort),
		errors.Is(err, auth.ErrPasswordTooLong),
		errors.Is(err, auth.ErrPasswordInvalid):
		invalidNewPassword().WriteCtx(w, r)

		return

	case err != nil:
		h.log.ErrorContext(ctx, "change password", slog.Any("error", err))
		httplib.ErrInternal.WriteCtx(w, r)

		return
	}

	http.SetCookie(w, h.sessions.Cookie(token))

	if err := httplib.RespondJSON(
		w,
		http.StatusOK,
		newMeResponse(auth.Principal{
			Method:      audit.MethodSession,
			AccountID:   acc.ID,
			Login:       acc.Login,
			DisplayName: acc.DisplayName,
			Email:       acc.Email,
			Source:      acc.Source,
			Role:        acc.Role,
			Permissions: auth.EffectivePermissions(acc.Role, acc.Permissions),
			CSRFToken:   csrf,
		}),
	); err != nil {
		h.log.WarnContext(
			ctx,
			"write password response",
			slog.Any("error", err),
		)
	}
}

// ResetPassword задаёт local-учётке новый пароль от имени админа; себе — 409:
// для своей учётки используется смена с текущим паролем.
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		httplib.ErrUnauthorized.WriteCtx(w, r)

		return
	}

	id, err := uuid.Parse(r.PathValue("user_id"))
	if err != nil {
		httplib.ErrNotFound.WriteCtx(w, r)

		return
	}

	if id == p.AccountID {
		httplib.NewHTTPError(
			http.StatusConflict,
			"self_modification_forbidden",
			"use password change with the current password instead",
		).WriteCtx(w, r)

		return
	}

	req, herr := httplib.Decode[resetPasswordRequest](r, h.maxBody)
	if herr != nil {
		herr.WriteCtx(w, r)

		return
	}

	if err := h.sessions.ResetPassword(ctx, id, req.NewPassword); err != nil {
		switch {
		case errors.Is(err, models.ErrNotFound):
			httplib.ErrNotFound.WriteCtx(w, r)
		case errors.Is(err, auth.ErrPasswordTooShort),
			errors.Is(err, auth.ErrPasswordTooLong),
			errors.Is(err, auth.ErrPasswordInvalid):
			invalidNewPassword().WriteCtx(w, r)
		default:
			h.log.ErrorContext(ctx, "reset password", slog.Any("error", err))
			httplib.ErrInternal.WriteCtx(w, r)
		}

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
