package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"support_bot/internal/audit"
)

func TestCSRF(t *testing.T) {
	const origin = "https://lk.example.com"

	h := CSRF(
		origin + "/",
	)(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	)

	tests := []struct {
		name, method, token, origin string
		want                        int
	}{
		{"no token", http.MethodDelete, "", "", 403},
		{"wrong token", http.MethodDelete, "bad", "", 403},
		{"evil origin", http.MethodDelete, "tok", "https://evil.example", 403},
		{"null origin", http.MethodDelete, "tok", "null", 403},
		{"ok with origin", http.MethodDelete, "tok", origin, 200},
		{"ok no origin", http.MethodPost, "tok", "", 200},
		{"safe method", http.MethodGet, "", "", 200},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/x", http.NoBody)

			req = req.WithContext(
				WithPrincipal(req.Context(), Principal{CSRFToken: "tok"}),
			)

			if tt.token != "" {
				req.Header.Set("X-Csrf-Token", tt.token)
			}

			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
			}

			if tt.want == 403 &&
				!strings.Contains(rec.Body.String(), "csrf_failed") {
				t.Fatalf("body = %s", rec.Body)
			}
		})
	}

	t.Run("token skips csrf", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/x", http.NoBody)

		req = req.WithContext(
			WithPrincipal(req.Context(), Principal{Method: audit.MethodToken}),
		)

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("no principal", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(
			rec,
			httptest.NewRequest(http.MethodPost, "/x", http.NoBody),
		)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d", rec.Code)
		}
	})
}

func TestCheckOrigin(t *testing.T) {
	h := CheckOrigin(
		"https://lk.example.com/",
	)(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
	)

	for origin, want := range map[string]int{
		"https://evil.example":   403,
		"":                       200,
		"https://lk.example.com": 200,
	} {
		req := httptest.NewRequest(http.MethodPost, "/x", http.NoBody)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != want {
			t.Fatalf("origin %q: status = %d", origin, rec.Code)
		}
	}
}
