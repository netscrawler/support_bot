package auth

import (
	"net/http"
	"slices"

	"support_bot/internal/audit"
	"support_bot/internal/pkg/httplib"
)

// SessionOnly — операции, запрещённые API-токену (шаблоны ServeMux "METHOD /path").
// Сюда же добавится привязка Telegram.
var SessionOnly = []string{
	"POST /api/v1/auth/tokens",
	"GET /api/v1/auth/sessions",
	"DELETE /api/v1/auth/sessions/{session_id}",
	"POST /api/v1/auth/password",
	"POST /api/v1/lk/users/{user_id}/reset-password",
}

// ErrSessionRequired — ответ API-токену на операцию из SessionOnly.
var ErrSessionRequired = httplib.NewHTTPError(
	http.StatusForbidden, "session_required",
	"this operation requires a browser session",
)

// RequireSession отклоняет API-токен на операциях из SessionOnly. Ставится после Authenticate.
func RequireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p, ok := PrincipalFrom(r.Context()); ok &&
			p.Method == audit.MethodToken && slices.Contains(SessionOnly, r.Pattern) {
			ErrSessionRequired.WriteCtx(w, r)

			return
		}

		next.ServeHTTP(w, r)
	})
}
