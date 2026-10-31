package auth

import (
	"net/http"
	"slices"

	"support_bot/internal/pkg/httplib"
)

// ErrPasswordChangeRequired — ответ учётке с флагом обязательной смены
// пароля на любой маршрут, кроме разрешённых (LK-LOC-05).
var ErrPasswordChangeRequired = httplib.NewHTTPError(
	http.StatusForbidden, "password_change_required",
	"the password must be changed before using this operation",
)

// passwordChangeAllowed — маршруты, доступные учётке, пока смена пароля
// обязательна. Logout не проходит аутентификацию и доступен всегда.
var passwordChangeAllowed = []string{
	"GET /api/v1/auth/me",
	"POST /api/v1/auth/password",
}

// RequirePasswordChange пропускает учётку с обязательной сменой пароля
// только на auth/me и смену пароля, остальное — 403 password_change_required.
// Ставится после Authenticate, до CSRF и проверки права.
func RequirePasswordChange(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p, ok := PrincipalFrom(r.Context()); ok && p.MustChangePassword &&
			!slices.Contains(passwordChangeAllowed, r.Pattern) {
			ErrPasswordChangeRequired.WriteCtx(w, r)

			return
		}

		next.ServeHTTP(w, r)
	})
}
