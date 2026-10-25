package auth

import (
	"context"
	"net/http"
	"net/netip"
	"strconv"
	"sync"
	"time"

	"support_bot/internal/pkg/httplib"
)

// RateLimiter — скользящее окно по IP в памяти процесса.
type RateLimiter struct {
	mu     sync.Mutex
	hits   map[netip.Prefix][]time.Time
	limit  int
	window time.Duration
	now    func() time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		hits:   make(map[netip.Prefix][]time.Time),
		limit:  limit,
		window: window,
		now:    time.Now,
	}
}

// Allow учитывает попытку; отказанная попытка в окно не попадает.
func (rl *RateLimiter) Allow(ip netip.Addr) (bool, time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	// IPv6-клиенту обычно выдаётся /64, иначе он обходит лимит сменой адреса.
	var key netip.Prefix

	if ip.IsValid() {
		ip = ip.Unmap()
		key = netip.PrefixFrom(ip, min(ip.BitLen(), 64)).Masked()
	}

	now := rl.now()
	hits := rl.fresh(rl.hits[key], now)

	if len(hits) < rl.limit {
		rl.hits[key] = append(hits, now)

		return true, 0
	}

	rl.hits[key] = hits

	retry := (hits[0].Add(rl.window).Sub(now) + time.Second - 1).Truncate(
		time.Second,
	)

	return false, max(retry, time.Second)
}

func (rl *RateLimiter) fresh(hits []time.Time, now time.Time) []time.Time {
	cut := now.Add(-rl.window)

	i := 0
	for i < len(hits) && !hits[i].After(cut) {
		i++
	}

	return hits[i:]
}

// Cleanup удаляет IP без свежих отметок.
func (rl *RateLimiter) Cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.now()

	for ip, hits := range rl.hits {
		if len(rl.fresh(hits, now)) == 0 {
			delete(rl.hits, ip)
		}
	}
}

// Run чистит карту раз в окно до отмены ctx.
func (rl *RateLimiter) Run(ctx context.Context) {
	t := time.NewTicker(rl.window)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			rl.Cleanup()
		}
	}
}

func Middleware(
	rl *RateLimiter,
	trusted []netip.Prefix,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if ok, retry := rl.Allow(ClientIP(r, trusted)); !ok {
				w.Header().
					Set("Retry-After", strconv.Itoa(int(retry.Seconds())))
				httplib.NewHTTPError(
					http.StatusTooManyRequests, "rate_limited",
					"too many attempts, retry later",
				).WriteCtx(w, r)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
