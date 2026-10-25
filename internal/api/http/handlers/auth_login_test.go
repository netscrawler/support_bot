package handlers

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"support_bot/internal/auth"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/pashagolub/pgxmock/v4"
)

const (
	testPW   = "S3cretPassw0rd!"
	selectQ  = "from accounts where login"
	updateQ  = "update accounts set failed_logins"
	auditQ   = "insert into audit_events"
	loginURL = "/api/v1/auth/login"
)

var testHash string

func TestMain(m *testing.M) {
	var err error

	if testHash, err = auth.HashPassword(testPW); err != nil {
		panic(err)
	}

	os.Exit(m.Run())
}

type errBody struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Error     string `json:"error"`
	RequestID string `json:"request_id"`
}

func anyArgs(n int) []any {
	a := make([]any, n)
	for i := range a {
		a[i] = pgxmock.AnyArg()
	}

	return a
}

// call выполняет вход с мок-пулом; setup задаёт ожидания пула.
func call(
	t *testing.T,
	setup func(pgxmock.PgxPoolIface),
	login, password string,
) (*httptest.ResponseRecorder, string) {
	t.Helper()

	pool, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(pool.Close)
	setup(pool)

	var logs bytes.Buffer

	h := NewAuthHandler(
		auth.NewLogin(
			pool,
		),
		nil,
		1024,
		slog.New(slog.NewTextHandler(&logs, nil)),
	)
	body, _ := json.Marshal(loginRequest{Login: login, Password: password})
	req := httptest.NewRequest(http.MethodPost, loginURL, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	req.RemoteAddr = "192.0.2.1:1234"

	rec := httptest.NewRecorder()
	h.Login(rec, req)

	return rec, logs.String()
}

func selectAccount(pool pgxmock.PgxPoolIface, login string) {
	hash := testHash
	pool.ExpectQuery(selectQ).WithArgs(login).WillReturnRows(
		pgxmock.NewRows([]string{
			"id", "login", "role", "source", "password_hash",
			"must_change_password", "failed_logins", "locked_until", "disabled",
		}).AddRow(
			pgtype.UUID{Bytes: [16]byte{1}, Valid: true}, login, "admin",
			"local", &hash, false, int32(0), pgtype.Timestamptz{}, false,
		),
	)
}

func TestLogin_InvalidCredentialsIdentical(t *testing.T) {
	unknown, unknownLog := call(t, func(p pgxmock.PgxPoolIface) {
		p.ExpectBegin()
		p.ExpectQuery(selectQ).WithArgs("nobody").WillReturnError(pgx.ErrNoRows)
		p.ExpectExec(auditQ).WithArgs(anyArgs(10)...).
			WillReturnResult(pgxmock.NewResult("INSERT", 1))
		p.ExpectCommit()
	}, "nobody", testPW)

	wrong, wrongLog := call(t, func(p pgxmock.PgxPoolIface) {
		p.ExpectBegin()
		selectAccount(p, "ivanov")
		p.ExpectExec(updateQ).WithArgs(anyArgs(3)...).
			WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		p.ExpectExec(auditQ).WithArgs(anyArgs(10)...).
			WillReturnResult(pgxmock.NewResult("INSERT", 1))
		p.ExpectCommit()
	}, "ivanov", "S3cretWr0ng!")

	var a, b errBody

	for rec, dst := range map[*httptest.ResponseRecorder]*errBody{
		unknown: &a, wrong: &b,
	} {
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d", rec.Code)
		}

		if err := json.Unmarshal(rec.Body.Bytes(), dst); err != nil {
			t.Fatal(err)
		}
	}

	a.RequestID, b.RequestID = "", ""
	if a != b || a.Error != "invalid_credentials" {
		t.Fatalf("bodies differ: %+v vs %+v", a, b)
	}

	for _, s := range []string{
		unknown.Body.String(), wrong.Body.String(), unknownLog, wrongLog,
	} {
		if strings.Contains(s, testPW) || strings.Contains(s, "S3cretWr0ng!") {
			t.Fatalf("password leaked: %q", s)
		}
	}
}

func TestLogin_Success(t *testing.T) {
	rec, _ := call(t, func(p pgxmock.PgxPoolIface) {
		p.ExpectBegin()
		selectAccount(p, "ivanov")
		p.ExpectExec("update accounts set failed_logins = 0").
			WithArgs(anyArgs(2)...).
			WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		p.ExpectExec(auditQ).WithArgs(anyArgs(10)...).
			WillReturnResult(pgxmock.NewResult("INSERT", 1))
		p.ExpectCommit()
	}, "ivanov", testPW)

	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("status = %d, body = %q", rec.Code, rec.Body.String())
	}
}

func TestLogin_InternalErrorNoLeak(t *testing.T) {
	rec, logs := call(t, func(p pgxmock.PgxPoolIface) {
		p.ExpectBegin().WillReturnError(errors.New("db down"))
	}, "ivanov", testPW)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}

	if !strings.Contains(logs, "check credentials") {
		t.Fatalf("error not logged: %q", logs)
	}

	for _, s := range []string{rec.Body.String(), logs} {
		if strings.Contains(s, testPW) || strings.Contains(s, "ivanov") {
			t.Fatalf("secret leaked: %q", s)
		}
	}
}
