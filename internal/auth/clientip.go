package auth

import (
	"fmt"
	"net/netip"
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
