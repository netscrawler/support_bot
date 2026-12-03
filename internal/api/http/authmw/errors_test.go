package authmw

import (
	"net/http"
	"testing"

	"support_bot/internal/pkg/httplib"
)

// TestFixedErrors проверяет сценарий fixed errors.
func TestFixedErrors(t *testing.T) {
	tests := []struct {
		name    string
		err     *httplib.HTTPError
		code    int
		kind    string
		message string
	}{
		{
			"csrf",
			ErrCSRF,
			http.StatusForbidden,
			"csrf_failed",
			"CSRF check failed",
		},
		{
			"session required",
			ErrSessionRequired,
			http.StatusForbidden,
			"session_required",
			"this operation requires a browser session",
		},
		{
			"password change required",
			ErrPasswordChangeRequired,
			http.StatusForbidden,
			"password_change_required",
			"the password must be changed before using this operation",
		},
		{
			"permission denied",
			ErrPermissionDenied,
			http.StatusForbidden,
			"permission_denied",
			"the account role does not grant access to this operation",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Code != tt.code || tt.err.Kind != tt.kind ||
				tt.err.Message != tt.message {
				t.Fatalf("error=%#v", tt.err)
			}
		})
	}
}
