package auth

import (
	"fmt"
	"net/http"
	"net/netip"
	"slices"
	"strings"
)

// ParseTrusted разбирает список CIDR доверенных прокси.
func ParseTrusted(cidrs []string) ([]netip.Prefix, error) {
	out := make([]netip.Prefix, 0, len(cidrs))

	for _, c := range cidrs {
		p, err := netip.ParsePrefix(c)
		if err != nil {
			return nil, fmt.Errorf("parse trusted proxy %q: %w", c, err)
		}

		out = append(out, p.Masked())
	}

	return out, nil
}

func isTrusted(a netip.Addr, trusted []netip.Prefix) bool {
	return slices.ContainsFunc(trusted, func(p netip.Prefix) bool {
		return p.Contains(a)
	})
}

// ClientIP возвращает адрес клиента; доверие только к заголовкам от наших прокси.
func ClientIP(r *http.Request, trusted []netip.Prefix) netip.Addr {
	var conn netip.Addr

	if ap, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
		conn = ap.Addr().Unmap()
	} else if a, err := netip.ParseAddr(r.RemoteAddr); err == nil {
		conn = a.Unmap()
	}

	if !isTrusted(conn, trusted) {
		return conn
	}

	last := conn

	for _, c := range slices.Backward(forwardedChain(r.Header)) {
		a, ok := parseNode(c)
		if !ok {
			return last
		}

		if !isTrusted(a, trusted) {
			return a
		}

		last = a
	}

	return last
}

// forwardedChain собирает X-Forwarded-For слева направо. Forwarded не читается:
// прокси обычно дописывает только XFF и пропускает клиентский Forwarded насквозь.
func forwardedChain(h http.Header) []string {
	vals := h.Values("X-Forwarded-For")
	if len(vals) == 0 {
		return nil
	}

	return strings.Split(strings.Join(vals, ","), ",")
}

func parseNode(s string) (netip.Addr, bool) {
	s = strings.Trim(strings.TrimSpace(s), `"`)

	if ap, err := netip.ParseAddrPort(s); err == nil {
		return ap.Addr().Unmap(), true
	}

	a, err := netip.ParseAddr(strings.Trim(s, "[]"))
	if err != nil {
		return netip.Addr{}, false
	}

	return a.Unmap(), true
}
