package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"testing"
	"time"
)

func newTestLimiter(now *time.Time) *RateLimiter {
	rl := NewRateLimiter(20, time.Minute)

	rl.now = func() time.Time { return *now }

	return rl
}

func TestRateLimiter(t *testing.T) {
	now := time.Unix(1000, 0)
	rl := newTestLimiter(&now)
	a, b := netip.MustParseAddr("1.1.1.1"), netip.MustParseAddr("2.2.2.2")

	for i := range 20 {
		if ok, _ := rl.Allow(a); !ok {
			t.Fatalf("request %d denied", i+1)
		}
	}

	ok, retry := rl.Allow(a)
	if ok || retry <= 0 || retry > time.Minute {
		t.Fatalf("21st: ok=%v retry=%v", ok, retry)
	}

	if ok, _ := rl.Allow(b); !ok {
		t.Fatal("other ip must be independent")
	}

	now = now.Add(61 * time.Second)

	if ok, _ := rl.Allow(a); !ok {
		t.Fatal("must be allowed after window")
	}
}

func TestRateLimiterCleanup(t *testing.T) {
	now := time.Unix(1000, 0)
	rl := newTestLimiter(&now)
	rl.Allow(netip.MustParseAddr("1.1.1.1"))

	rl.Cleanup()

	if len(rl.hits) != 1 {
		t.Fatal("fresh key must stay")
	}

	now = now.Add(2 * time.Minute)

	rl.Cleanup()

	if len(rl.hits) != 0 {
		t.Fatal("stale key must be removed")
	}
}

func TestMiddleware(t *testing.T) {
	now := time.Unix(1000, 0)
	h := Middleware(
		newTestLimiter(&now),
		nil,
	)(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	)

	var rec *httptest.ResponseRecorder

	for range 21 {
		r := httptest.NewRequest(http.MethodPost, "/login", http.NoBody)

		r.RemoteAddr = "203.0.113.5:1000"
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, r)
	}

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("code %d", rec.Code)
	}

	if n, err := strconv.Atoi(
		rec.Header().Get("Retry-After"),
	); err != nil ||
		n < 1 {
		t.Fatalf("Retry-After %q", rec.Header().Get("Retry-After"))
	}

	var body struct {
		Kind string `json:"error"`
	}

	if err := json.Unmarshal(
		rec.Body.Bytes(),
		&body,
	); err != nil ||
		body.Kind != "rate_limited" {
		t.Fatalf("body %s", rec.Body.String())
	}
}
