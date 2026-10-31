package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"support_bot/internal/audit"
)

// Сценарий LK-LOC-05: первому входу учётки из ctl user create (флаг стоит)
// закрыто всё, кроме me и смены пароля; после смены флага маршрут lk открыт.
func TestRequirePasswordChange(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	do := func(pattern string, must bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/x", http.NoBody)

		req.Pattern = pattern
		req = req.WithContext(WithPrincipal(
			req.Context(),
			Principal{Method: audit.MethodSession, MustChangePassword: must},
		))

		rec := httptest.NewRecorder()
		RequirePasswordChange(ok).ServeHTTP(rec, req)

		return rec
	}

	for _, p := range passwordChangeAllowed {
		if rec := do(p, true); rec.Code != http.StatusOK {
			t.Errorf("must-change on %q: %d", p, rec.Code)
		}
	}

	rec := do("POST /api/v1/lk/users/{user_id}/reset-password", true)
	if rec.Code != http.StatusForbidden ||
		!strings.Contains(rec.Body.String(), "password_change_required") {
		t.Errorf("must-change on lk route: %d %s", rec.Code, rec.Body)
	}

	if rec := do(
		"POST /api/v1/lk/users/{user_id}/reset-password",
		false,
	); rec.Code != http.StatusOK {
		t.Errorf("after change on lk route: %d", rec.Code)
	}
}
