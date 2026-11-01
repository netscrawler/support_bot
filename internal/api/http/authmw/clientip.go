package authmw

import (
	"net/http"
	"net/netip"
	"slices"
	"strings"
)

func isTrusted(a netip.Addr, trusted []netip.Prefix) bool {
	return slices.ContainsFunc(
		trusted,
		func(p netip.Prefix) bool { return p.Contains(a) },
	)
}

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

func forwardedChain(h http.Header) []string {
	vals := h.Values("X-Forwarded-For")
	if len(vals) == 0 {
		return nil
	}

	return strings.Split(strings.Join(vals, ","), ",")
}

func parseNode(s string) (netip.Addr, bool) {
	s = strings.Trim(strings.TrimSpace(s), "\"")
	if ap, err := netip.ParseAddrPort(s); err == nil {
		return ap.Addr().Unmap(), true
	}

	a, err := netip.ParseAddr(strings.Trim(s, "[]"))
	if err != nil {
		return netip.Addr{}, false
	}

	return a.Unmap(), true
}
