package auth

import (
	"context"
	"net/netip"
	"sync"
	"time"
)

// RateLimiter — скользящее окно по IP в памяти процесса.
type RateLimiter struct {
	// mu — мьютекс защиты изменяемого состояния.
	mu sync.Mutex
	// hits — времена попыток входа по IP-адресу.
	hits map[netip.Prefix][]time.Time
	// limit — допустимое число попыток в окне.
	limit int
	// window — длительность окна подсчёта попыток.
	window time.Duration
	// now — источник текущего времени.
	now func() time.Time
}

// NewRateLimiter — создаёт ограничитель числа попыток для одного IP-адреса.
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

// fresh — оставляет попытки, попадающие в текущее окно ограничения.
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
