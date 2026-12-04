// SPDX-License-Identifier: AGPL-3.0-or-later

// Package ratelimit is a token bucket per key, bounded in memory.
package ratelimit

import (
	"slices"
	"sync"
	"time"

	"github.com/heliopsy/tix/internal/clock"
)

// Limiter is a token bucket per key. Buckets that have refilled to full carry
// no state worth keeping, so they are dropped once the map grows past its
// bound rather than accumulating one entry per key ever seen.
type Limiter struct {
	clk      clock.Clock
	interval time.Duration
	burst    int
	max      int

	mu      sync.Mutex
	buckets map[string]*bucket
}

// bucket is one key's allowance and the instant it was last refilled.
type bucket struct {
	tokens float64
	at     time.Time
}

// New returns a limiter that refills one token every interval, up to burst
// tokens, tracking at most max keys.
func New(clk clock.Clock, interval time.Duration, burst, max int) *Limiter {
	if burst < 1 {
		burst = 1
	}
	if max < 1 {
		max = 1
	}
	return &Limiter{clk: clk, interval: interval, burst: burst, max: max, buckets: map[string]*bucket{}}
}

// Take spends a token for key and returns zero, or returns how long until the
// next token refills when there is none to spend. An empty key is never
// limited.
func (l *Limiter) Take(key string) time.Duration {
	if key == "" {
		return 0
	}
	now := l.clk.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) >= l.max {
			l.evict(now)
		}
		b = &bucket{tokens: float64(l.burst), at: now}
		l.buckets[key] = b
	}
	if l.interval > 0 {
		b.tokens += now.Sub(b.at).Seconds() / l.interval.Seconds()
	}
	if b.tokens > float64(l.burst) {
		b.tokens = float64(l.burst)
	}
	b.at = now
	if b.tokens < 1 {
		if l.interval <= 0 {
			return time.Hour
		}
		return max(time.Duration((1-b.tokens)*float64(l.interval)), time.Second)
	}
	b.tokens--
	return 0
}

// evict drops the keys whose allowance has already refilled, then the oldest
// one if every key is still spending.
func (l *Limiter) evict(now time.Time) {
	for key, b := range l.buckets {
		refilled := b.tokens
		if l.interval > 0 {
			refilled += now.Sub(b.at).Seconds() / l.interval.Seconds()
		}
		if refilled >= float64(l.burst) {
			delete(l.buckets, key)
		}
	}
	if len(l.buckets) < l.max {
		return
	}
	var oldest string
	var at time.Time
	for key, b := range l.buckets {
		if oldest == "" || b.at.Before(at) {
			oldest, at = key, b.at
		}
	}
	delete(l.buckets, oldest)
}

// Keys returns the keys holding an allowance, sorted.
func (l *Limiter) Keys() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	keys := make([]string, 0, len(l.buckets))
	for key := range l.buckets {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

// Tokens returns what is left of key's allowance as of its last take, and
// false when the limiter holds none for it.
func (l *Limiter) Tokens(key string) (float64, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.buckets[key]
	if !ok {
		return 0, false
	}
	return b.tokens, true
}
