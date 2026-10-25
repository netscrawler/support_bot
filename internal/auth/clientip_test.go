package auth

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestClientIP(t *testing.T) {
	trusted, err := ParseTrusted([]string{"10.0.0.0/8"})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		remote string
		hdr    map[string]string
		want   string
	}{
		{"no headers", "203.0.113.5:1000", nil, "203.0.113.5"},
		{
			"untrusted ignores xff",
			"203.0.113.5:1000",
			map[string]string{"X-Forwarded-For": "6.6.6.6"},
			"203.0.113.5",
		},
		{
			"trusted xff",
			"10.0.0.1:1000",
			map[string]string{"X-Forwarded-For": "1.2.3.4, 10.0.0.2"},
			"1.2.3.4",
		},
		{
			"spoofed left",
			"10.0.0.1:1000",
			map[string]string{"X-Forwarded-For": "9.9.9.9, 1.2.3.4"},
			"1.2.3.4",
		},
		{
			"forwarded ignored",
			"10.0.0.1:1000",
			map[string]string{"Forwarded": "for=1.2.3.4;proto=https"},
			"10.0.0.1",
		},
		{
			"client forwarded does not override proxy xff",
			"10.0.0.1:1000",
			map[string]string{
				"Forwarded":       "for=6.6.6.6",
				"X-Forwarded-For": "1.2.3.4",
			},
			"1.2.3.4",
		},
		{
			"xff v6",
			"10.0.0.1:1000",
			map[string]string{"X-Forwarded-For": "2001:db8::1"},
			"2001:db8::1",
		},
		{
			"unknown stops",
			"10.0.0.1:1000",
			map[string]string{"X-Forwarded-For": "1.2.3.4, unknown, 10.0.0.2"},
			"10.0.0.2",
		},
		{
			"all trusted",
			"10.0.0.1:1000",
			map[string]string{"X-Forwarded-For": "10.0.0.9, 10.0.0.2"},
			"10.0.0.9",
		},
		{
			"mapped remote",
			"[::ffff:10.0.0.1]:1234",
			map[string]string{"X-Forwarded-For": "1.2.3.4"},
			"1.2.3.4",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", http.NoBody)

			r.RemoteAddr = tc.remote

			for k, v := range tc.hdr {
				r.Header.Set(k, v)
			}

			if got := ClientIP(
				r,
				trusted,
			); got != netip.MustParseAddr(
				tc.want,
			) {
				t.Fatalf("got %v, want %s", got, tc.want)
			}
		})
	}
}

func TestParseTrustedInvalid(t *testing.T) {
	if _, err := ParseTrusted([]string{"nope"}); err == nil {
		t.Fatal("expected error")
	}
}
