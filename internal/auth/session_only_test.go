package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"support_bot/internal/audit"
)

func TestRequireSession(t *testing.T) {
	h := RequireSession(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	)

	do := func(pattern string, m audit.Method) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/x", http.NoBody)

		req.Pattern = pattern
		req = req.WithContext(
			WithPrincipal(req.Context(), Principal{Method: m}),
		)

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		return rec
	}

	for _, p := range SessionOnly {
		rec := do(p, audit.MethodToken)
		if rec.Code != http.StatusForbidden ||
			!strings.Contains(rec.Body.String(), "session_required") {
			t.Errorf("token on %q: %d %s", p, rec.Code, rec.Body)
		}

		if rec := do(p, audit.MethodSession); rec.Code != http.StatusOK {
			t.Errorf("session on %q: %d", p, rec.Code)
		}
	}

	if rec := do(
		"GET /api/v1/auth/me",
		audit.MethodToken,
	); rec.Code != http.StatusOK {
		t.Errorf("token on other pattern: %d", rec.Code)
	}
}
