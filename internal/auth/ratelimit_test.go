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

func TestRateLimiterPrefix(t *testing.T) {
	now := time.Unix(1000, 0)
	rl := newTestLimiter(&now)

	for i := range 20 {
		a := netip.MustParseAddr("2001:db8:1:2::" + strconv.Itoa(i+1))
		if ok, _ := rl.Allow(a); !ok {
			t.Fatalf("v6 request %d denied", i+1)
		}
	}

	if ok, _ := rl.Allow(netip.MustParseAddr("2001:db8:1:2::ff")); ok {
		t.Fatal("21st address of the same /64 must be denied")
	}

	if ok, _ := rl.Allow(netip.MustParseAddr("2001:db8:1:3::1")); !ok {
		t.Fatal("other /64 must be independent")
	}

	v4 := netip.MustParseAddr("203.0.113.5")
	for i := range 20 {
		// mapped и обычная форма — один ключ
		a := v4
		if i%2 == 1 {
			a = netip.MustParseAddr("::ffff:203.0.113.5")
		}

		if ok, _ := rl.Allow(a); !ok {
			t.Fatalf("v4 request %d denied", i+1)
		}
	}

	if ok, _ := rl.Allow(v4); ok {
		t.Fatal("21st v4 must be denied")
	}

	if ok, _ := rl.Allow(netip.MustParseAddr("203.0.113.6")); !ok {
		t.Fatal("neighbour v4 must be independent")
	}
}

func TestRateLimiterCleanupV6(t *testing.T) {
	now := time.Unix(1000, 0)
	rl := newTestLimiter(&now)
	rl.Allow(netip.MustParseAddr("2001:db8:1:2::1"))

	now = now.Add(2 * time.Minute)

	rl.Cleanup()

	if len(rl.hits) != 0 {
		t.Fatal("stale v6 key must be removed")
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
