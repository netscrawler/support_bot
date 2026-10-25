package http

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"support_bot/internal/api/http/handlers"
	"support_bot/internal/lk"
	"support_bot/internal/models"
)

type notFoundProvider struct{}

func (notFoundProvider) GenerateReport(
	context.Context,
	string,
) (models.Data, error) {
	return models.Data{}, models.ErrNotFound
}

func serve(
	t *testing.T,
	enabled bool,
	method, target string,
) *httptest.ResponseRecorder {
	t.Helper()

	log := slog.New(slog.DiscardHandler)
	s := New(
		&Config{MaxBodyBytes: 1024},
		&lk.Config{Enabled: enabled},
		handlers.NewHandler(notFoundProvider{}, log),
		log,
	)
	rec := httptest.NewRecorder()
	s.srv.Handler.ServeHTTP(
		rec,
		httptest.NewRequest(method, target, http.NoBody),
	)

	return rec
}

func TestServer_NotFoundJSON(t *testing.T) {
	tests := []struct {
		name    string
		enabled bool
		method  string
		target  string
		noStore bool
	}{
		{"auth disabled", false, http.MethodGet, "/api/v1/auth/me", true},
		{"lk disabled", false, http.MethodGet, "/api/v1/lk/x/y", true},
		{
			"public still routed", false, http.MethodGet,
			"/api/v1/public/report/3f0c1c2e-8f55-4c1e-9a3b-0d6a1f1f2b3c", false,
		},
		{"lk enabled", true, http.MethodGet, "/api/v1/lk/nope", true},
		{"auth enabled post", true, http.MethodPost, "/api/v1/auth/x", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, tt.enabled, tt.method, tt.target)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d", rec.Code)
			}

			var body struct {
				Error     string `json:"error"`
				RequestID string `json:"request_id"`
			}

			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("body: %v: %q", err, rec.Body.String())
			}

			if body.Error != "not_found" {
				t.Fatalf("error = %q", body.Error)
			}

			id := rec.Header().Get("X-Request-ID")
			if body.RequestID == "" || body.RequestID != id {
				t.Fatalf("request_id %q != header %q", body.RequestID, id)
			}

			noStore := rec.Header().Get("Cache-Control") == "no-store"
			if noStore != tt.noStore {
				t.Fatalf("no-store = %v", noStore)
			}
		})
	}
}
