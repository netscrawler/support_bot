package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Ожидания захардкожены по матрице ТЗ 4.1 и не читают таблицу из кода.
func TestAllowed(t *testing.T) {
	tests := []struct {
		role string
		perm Perm
		want bool
	}{
		{RoleAdmin, PermSelfManage, true},
		{RoleEditor, PermSelfManage, true},
		{RoleViewer, PermSelfManage, true},
		{RoleAdmin, PermUsersManage, true},
		{RoleEditor, PermUsersManage, false},
		{RoleViewer, PermUsersManage, false},
		{"root", PermSelfManage, false},    // неизвестная роль
		{RoleAdmin, "reports.read", false}, // неизвестное право
		{"", PermSelfManage, false},
		{RoleAdmin, "", false},
	}

	for _, tt := range tests {
		if got := Allowed(tt.role, tt.perm); got != tt.want {
			t.Errorf(
				"Allowed(%q, %q) = %v, want %v",
				tt.role,
				tt.perm,
				got,
				tt.want,
			)
		}
	}
}

func TestKnown(t *testing.T) {
	tests := []struct {
		perm Perm
		want bool
	}{
		{PermSelfManage, true},
		{PermUsersManage, true},
		{"reports.read", false}, // не объявлено в матрице
		{"", false},
	}

	for _, tt := range tests {
		if got := Known(tt.perm); got != tt.want {
			t.Errorf("Known(%q) = %v, want %v", tt.perm, got, tt.want)
		}
	}
}

// RequirePerm: без Principal и при роли без права — 403 permission_denied.
func TestRequirePerm(t *testing.T) {
	tests := []struct {
		name         string
		perm         Perm
		role         string
		hasPrincipal bool
		want         int
	}{
		{"admin allowed", PermUsersManage, RoleAdmin, true, 200},
		{"editor denied", PermUsersManage, RoleEditor, true, 403},
		{"viewer denied", PermUsersManage, RoleViewer, true, 403},
		{"viewer self manage", PermSelfManage, RoleViewer, true, 200},
		{"no principal", PermUsersManage, "", false, 403},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := RequirePerm(tt.perm)(
				http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(http.StatusOK)
				}),
			)

			req := httptest.NewRequest(http.MethodGet, "/x", http.NoBody)
			if tt.hasPrincipal {
				req = req.WithContext(
					WithPrincipal(req.Context(), Principal{Role: tt.role}),
				)
			}

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
			}

			if tt.want == 403 &&
				!strings.Contains(rec.Body.String(), "permission_denied") {
				t.Fatalf("body = %s", rec.Body)
			}
		})
	}
}
