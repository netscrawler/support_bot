package auth

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"support_bot/internal/audit"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/pashagolub/pgxmock/v4"
)

const (
	getTokSQL   = "from api_tokens t join accounts a"
	touchTokSQL = "update api_tokens"
	rawToken    = "lk_secret"
)

var tokCols = []string{
	"id", "account_id", "expires_at", "last_used_at", "revoked_at", "login",
	"display_name", "email", "source", "role", "permissions", "disabled",
	"must_change_password",
}

func expectTokenRow(
	pool pgxmock.PgxPoolIface,
	id uuid.UUID,
	expires time.Duration,
	last, revoked pgtype.Timestamptz,
	disabled bool,
) {
	pool.ExpectQuery(getTokSQL).WithArgs(HashToken(rawToken)).WillReturnRows(
		pgxmock.NewRows(tokCols).AddRow(
			pgID(id), pgID(id), ts(expires), last, revoked,
			"ivanov", "Ivanov", "i@x", "local", "editor",
			[]string{"publish_reports"}, disabled, false,
		),
	)
}

// tokenCase прогоняет запрос с заголовком Authorization (и опционально cookie) через Authenticate.
func tokenCase(
	t *testing.T,
	pool pgxmock.PgxPoolIface,
	s *Sessions,
	authz, cookie string,
) (*httptest.ResponseRecorder, *Principal, *audit.Actor) {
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
	r.Header.Set("Authorization", authz)

	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: CookieName, Value: cookie})
	}

	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if err := pool.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}

	return w, p, a
}

func TestAuthenticate_Bearer(t *testing.T) {
	s, pool := newSessions(t, true)
	id := uuid.New()

	expectTokenRow(
		pool,
		id,
		time.Hour,
		ts(-time.Second),
		pgtype.Timestamptz{},
		false,
	)

	w, p, a := tokenCase(t, pool, s, "bearer "+rawToken, "")
	if w.Code != http.StatusOK || p == nil {
		t.Fatalf("code=%d p=%v", w.Code, p)
	}

	if p.Method != audit.MethodToken || p.TokenID != id ||
		p.SessionID != uuid.Nil ||
		p.CSRFToken != "" ||
		p.Role != "editor" ||
		!slices.Equal(p.Permissions, []string{"publish_reports"}) ||
		a.Method != audit.MethodToken ||
		a.ID != id {
		t.Fatalf("principal=%+v actor=%+v", p, a)
	}
}

func TestAuthenticate_BearerRejected(t *testing.T) {
	tests := []struct {
		name     string
		expires  time.Duration
		revoked  pgtype.Timestamptz
		disabled bool
	}{
		{"expired 1s ago", -time.Second, pgtype.Timestamptz{}, false},
		{"expires exactly now", 0, pgtype.Timestamptz{}, false},
		{"revoked", time.Hour, ts(-time.Minute), false},
		{"disabled", time.Hour, pgtype.Timestamptz{}, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, pool := newSessions(t, true)

			expectTokenRow(
				pool,
				uuid.New(),
				tc.expires,
				ts(-time.Second),
				tc.revoked,
				tc.disabled,
			)

			if w, p, _ := tokenCase(
				t,
				pool,
				s,
				"Bearer "+rawToken,
				"",
			); w.Code != http.StatusUnauthorized ||
				p != nil {
				t.Fatalf("code=%d p=%v", w.Code, p)
			}
		})
	}
}

func TestAuthenticate_BearerUnknownAndMalformed(t *testing.T) {
	s, pool := newSessions(t, true)
	pool.ExpectQuery(getTokSQL).
		WithArgs(HashToken(rawToken)).
		WillReturnError(pgx.ErrNoRows)

	// Без cookie сессия не запрашивается: ожидаемый запрос ровно один.
	if w, _, _ := tokenCase(
		t,
		pool,
		s,
		"Bearer "+rawToken,
		"",
	); w.Code != http.StatusUnauthorized {
		t.Fatalf("unknown: code=%d", w.Code)
	}

	for _, h := range []string{"Basic xxx", "Bearer", "Bearer ", "Bearer nope"} {
		s, pool := newSessions(t, true) // любой запрос в БД провалит тест

		if w, _, _ := tokenCase(
			t,
			pool,
			s,
			h,
			"",
		); w.Code != http.StatusUnauthorized {
			t.Fatalf("%q: code=%d", h, w.Code)
		}
	}
}

func TestAuthenticate_BearerAndCookie(t *testing.T) {
	s, pool := newSessions(t, true)

	w, p, _ := tokenCase(t, pool, s, "Bearer "+rawToken, "tok")
	if w.Code != http.StatusBadRequest || p != nil ||
		!strings.Contains(w.Body.String(), "ambiguous_auth") {
		t.Fatalf("code=%d body=%s", w.Code, w.Body)
	}
}

func TestLookupToken_Touch(t *testing.T) {
	tests := []struct {
		name  string
		last  pgtype.Timestamptz
		touch bool
	}{
		{"fresh", ts(-30 * time.Second), false},
		{"stale", ts(-2 * time.Minute), true},
		{"never used", pgtype.Timestamptz{}, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, pool := newSessions(t, true)
			id := uuid.New()

			expectTokenRow(
				pool,
				id,
				time.Hour,
				tc.last,
				pgtype.Timestamptz{},
				false,
			)

			if tc.touch {
				pool.ExpectExec(touchTokSQL).WithArgs(pgID(id), ts(0)).
					WillReturnResult(pgxmock.NewResult("UPDATE", 1))
			}

			if _, ok, err := s.LookupToken(
				t.Context(),
				rawToken,
			); err != nil ||
				!ok {
				t.Fatalf("ok=%v err=%v", ok, err)
			}

			if err := pool.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestBearer_PostWithoutCSRF(t *testing.T) {
	s, pool := newSessions(t, true)

	expectTokenRow(
		pool,
		uuid.New(),
		time.Hour,
		ts(-time.Second),
		pgtype.Timestamptz{},
		false,
	)

	h := s.Authenticate(nil, slog.New(slog.DiscardHandler))(
		CSRF("https://lk.example.com")(
			http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
		),
	)
	r := httptest.NewRequest(http.MethodPost, "/", http.NoBody)
	r.Header.Set("Authorization", "Bearer "+rawToken)

	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("code=%d", w.Code)
	}
}

const (
	countTokSQL  = "select count\\(\\*\\) from api_tokens"
	insertTokSQL = "insert into api_tokens"
	getOwnTokSQL = "select id, revoked_at from api_tokens"
	revokeTokSQL = "update api_tokens set revoked_at"
)

func tokenCtx(acc uuid.UUID) context.Context {
	return audit.WithActor(context.Background(), audit.Actor{
		ID: acc, Login: sessionAcc, IP: testIP, Method: audit.MethodSession,
	})
}

func TestCreateToken(t *testing.T) {
	s, pool := newSessions(t, true)
	acc := uuid.New()

	expectPrelude(pool, acc)
	pool.ExpectQuery(countTokSQL).WithArgs(pgID(acc), ts(0)).
		WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(int64(19)))

	var ins, details capture

	pool.ExpectExec(insertTokSQL).WithArgs(
		pgxmock.AnyArg(),
		pgID(acc), "ci", &ins, &ins, ts(0), ts(30*24*time.Hour),
	).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	pool.ExpectExec(auditSQL).WithArgs(
		pgID(acc), sessionAcc, &testIP, "session", "token.create", "api_token",
		pgxmock.AnyArg(), "success", &details, "",
	).WillReturnResult(pgxmock.NewResult("INSERT", 1))
	pool.ExpectCommit()

	got, err := s.CreateToken(tokenCtx(acc), acc, "ci", 30)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(got.Token, tokenPrefix) || len(got.Token) != 46 ||
		got.Prefix != got.Token[:11] {
		t.Fatalf("token=%q prefix=%q", got.Token, got.Prefix)
	}

	// ins: hash, prefix (name/ids/timestamps сверены в WithArgs).
	if !bytes.Equal(ins.args[0].([]byte), HashToken(got.Token)) ||
		ins.args[1] != got.Prefix {
		t.Fatalf("insert args: %v", ins.args)
	}

	for _, a := range ins.args {
		if a == got.Token {
			t.Fatal("plain token passed to INSERT")
		}
	}

	if !strings.Contains(string(details.args[0].([]byte)), `"name":"ci"`) ||
		strings.Contains(string(details.args[0].([]byte)), got.Token) {
		t.Fatalf("audit details: %s", details.args[0])
	}

	if err := pool.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCreateToken_Limit(t *testing.T) {
	s, pool := newSessions(t, true)
	acc := uuid.New()

	expectPrelude(pool, acc)
	pool.ExpectQuery(countTokSQL).WithArgs(pgID(acc), ts(0)).
		WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(int64(20)))
	pool.ExpectRollback()

	if _, err := s.CreateToken(
		tokenCtx(acc), acc, "ci", 30,
	); !errors.Is(err, ErrCredentialLimit) {
		t.Fatalf("err = %v", err)
	}

	if err := pool.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestRevokeToken(t *testing.T) {
	acc, id := uuid.New(), uuid.New()
	cols := []string{"id", "revoked_at"}

	tests := []struct {
		name  string
		setup func(pgxmock.PgxPoolIface)
		want  bool
	}{
		{"active", func(p pgxmock.PgxPoolIface) {
			p.ExpectBegin()
			p.ExpectQuery(getOwnTokSQL).WithArgs(pgID(id), pgID(acc)).
				WillReturnRows(pgxmock.NewRows(cols).
					AddRow(pgID(id), pgtype.Timestamptz{}))
			p.ExpectExec(revokeTokSQL).WithArgs(pgID(id), pgID(acc), ts(0)).
				WillReturnResult(pgxmock.NewResult("UPDATE", 1))
			p.ExpectExec(auditSQL).WithArgs(
				pgID(acc), sessionAcc, &testIP, "session", "token.revoke",
				"api_token", id.String(), "success", []byte("{}"), "",
			).WillReturnResult(pgxmock.NewResult("INSERT", 1))
			p.ExpectCommit()
		}, true},
		{"already revoked", func(p pgxmock.PgxPoolIface) {
			p.ExpectBegin()
			p.ExpectQuery(getOwnTokSQL).WithArgs(pgID(id), pgID(acc)).
				WillReturnRows(pgxmock.NewRows(cols).AddRow(pgID(id), ts(-time.Hour)))
			p.ExpectCommit()
		}, true},
		{"unknown", func(p pgxmock.PgxPoolIface) {
			p.ExpectBegin()
			p.ExpectQuery(getOwnTokSQL).WithArgs(pgID(id), pgID(acc)).
				WillReturnError(pgx.ErrNoRows)
			p.ExpectCommit()
		}, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, pool := newSessions(t, true)
			tc.setup(pool)

			got, err := s.RevokeToken(tokenCtx(acc), acc, id)
			if err != nil || got != tc.want {
				t.Fatalf("got=%v err=%v", got, err)
			}

			if err := pool.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
