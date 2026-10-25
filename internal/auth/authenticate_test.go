package auth

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"support_bot/internal/audit"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v4"
)

const (
	getSessSQL = "from sessions s join accounts a"
	touchSQL   = "update sessions"
)

var sessCols = []string{
	"id", "account_id", "csrf_token", "created_at", "last_request_at", "login",
	"display_name", "email", "source", "role", "permissions", "disabled",
	"must_change_password",
}

// authCase прогоняет запрос с cookie через Authenticate; возвращает код и Principal из next.
func authCase(
	t *testing.T,
	pool pgxmock.PgxPoolIface,
	s *Sessions,
	cookie string,
) (int, *Principal, *audit.Actor) {
	t.Helper()

	var (
		p *Principal
		a *audit.Actor
	)

	h := s.Authenticate(nil, slog.New(slog.DiscardHandler))(
		http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			pr, _ := PrincipalFrom(r.Context())
			ac, _ := audit.ActorFrom(r.Context())

			p, a = &pr, &ac
		}),
	)

	r := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: CookieName, Value: cookie})
	}

	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if err := pool.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}

	return w.Code, p, a
}

func expectSession(
	pool pgxmock.PgxPoolIface,
	id uuid.UUID,
	created, last time.Duration,
	role string,
	disabled bool,
) {
	pool.ExpectQuery(getSessSQL).WithArgs(HashToken("tok")).WillReturnRows(
		pgxmock.NewRows(sessCols).AddRow(
			pgID(
				id,
			), pgID(id), "csrf", ts(created).Time, ts(last).Time, "ivanov",
			"Ivanov", "i@x", "local", role, []string{"publish_reports"}, disabled, true,
		),
	)
}

func TestAuthenticate_NoCookie(t *testing.T) {
	s, pool := newSessions(t, true)

	if code, p, _ := authCase(
		t,
		pool,
		s,
		"",
	); code != http.StatusUnauthorized ||
		p != nil {
		t.Fatalf("code=%d p=%v", code, p)
	}
}

func TestAuthenticate_UnknownCookie(t *testing.T) {
	s, pool := newSessions(t, true)

	pool.ExpectQuery(getSessSQL).
		WithArgs(HashToken("tok")).
		WillReturnError(pgx.ErrNoRows)

	if code, p, _ := authCase(
		t,
		pool,
		s,
		"tok",
	); code != http.StatusUnauthorized ||
		p != nil {
		t.Fatalf("code=%d p=%v", code, p)
	}
}

func TestAuthenticate_DBError(t *testing.T) {
	s, pool := newSessions(t, true)

	pool.ExpectQuery(getSessSQL).
		WithArgs(HashToken("tok")).
		WillReturnError(io.ErrUnexpectedEOF)

	if code, _, _ := authCase(
		t,
		pool,
		s,
		"tok",
	); code != http.StatusInternalServerError {
		t.Fatalf("code=%d", code)
	}
}

func TestAuthenticate_Timeouts(t *testing.T) {
	tests := []struct {
		name          string
		created, last time.Duration
		disabled      bool
		want          int
	}{
		{
			"idle exactly 8h",
			-time.Hour,
			-IdleTimeout,
			false,
			http.StatusUnauthorized,
		},
		{
			"idle 8h-1s",
			-time.Hour,
			-IdleTimeout + time.Second,
			false,
			http.StatusOK,
		},
		{
			"absolute exactly 7d",
			-AbsoluteTimeout,
			-time.Second,
			false,
			http.StatusUnauthorized,
		},
		{
			"absolute 7d-1s",
			-AbsoluteTimeout + time.Second,
			-time.Second,
			false,
			http.StatusOK,
		},
		{"disabled", -time.Hour, -time.Second, true, http.StatusUnauthorized},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, pool := newSessions(t, true)
			id := uuid.New()

			expectSession(pool, id, tc.created, tc.last, "editor", tc.disabled)

			if tc.want == http.StatusOK && -tc.last >= touchInterval {
				pool.ExpectExec(touchSQL).WithArgs(pgID(id), ts(0)).
					WillReturnResult(pgxmock.NewResult("UPDATE", 1))
			}

			code, p, a := authCase(t, pool, s, "tok")
			if code != tc.want {
				t.Fatalf("code=%d want %d", code, tc.want)
			}

			if tc.want != http.StatusOK {
				return
			}

			if p.Role != "editor" || p.CSRFToken != "csrf" ||
				p.AccountID != id ||
				!slices.Equal(p.Permissions, []string{"publish_reports"}) ||
				a.ID != id ||
				a.Method != audit.MethodSession {
				t.Fatalf("principal=%+v actor=%+v", p, a)
			}
		})
	}
}

func TestAuthenticate_Touch(t *testing.T) {
	s, pool := newSessions(t, true)

	expectSession(
		pool,
		uuid.New(),
		-time.Hour,
		-30*time.Second,
		"viewer",
		false,
	)

	if code, _, _ := authCase(t, pool, s, "tok"); code != http.StatusOK {
		t.Fatalf("fresh: code=%d", code)
	}

	// Старше минуты — TouchSession с now (проверяется в Timeouts); здесь явно.
	s, pool = newSessions(t, true)

	id := uuid.New()

	expectSession(pool, id, -time.Hour, -2*time.Minute, "viewer", false)
	pool.ExpectExec(touchSQL).WithArgs(pgID(id), ts(0)).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	if code, _, _ := authCase(t, pool, s, "tok"); code != http.StatusOK {
		t.Fatalf("stale: code=%d", code)
	}
}

func TestEffectivePermissions(t *testing.T) {
	stored := []string{"publish_reports"}

	if got := EffectivePermissions("admin", nil); !slices.Equal(
		got, []string{"manage_delivery", "publish_reports"},
	) {
		t.Fatalf("admin: %v", got)
	}

	if got := EffectivePermissions(
		"editor",
		stored,
	); !slices.Equal(
		got,
		stored,
	) {
		t.Fatalf("editor: %v", got)
	}

	if got := EffectivePermissions("editor", nil); got == nil || len(got) != 0 {
		t.Fatalf("editor nil: %#v", got)
	}

	if got := EffectivePermissions(
		"viewer",
		stored,
	); got == nil ||
		len(got) != 0 {
		t.Fatalf("viewer: %#v", got)
	}
}
