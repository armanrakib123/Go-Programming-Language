package hldprojects

import (
	"sync"
	"time"
)

// SlidingWindowLimiter প্রোডাকশন Rate Limiter-এর Sliding Window Log মডেল করে।
type SlidingWindowLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string][]time.Time
}

func NewSlidingWindowLimiter(limit int, window time.Duration) *SlidingWindowLimiter {
	return &SlidingWindowLimiter{limit: limit, window: window, hits: make(map[string][]time.Time)}
}

func (l *SlidingWindowLimiter) Allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	cutoff := now.Add(-l.window)
	ts := l.hits[key]
	idx := 0
	for idx < len(ts) && !ts[idx].After(cutoff) {
		idx++
	}
	ts = ts[idx:]
	if len(ts) >= l.limit {
		l.hits[key] = ts
		return false
	}
	ts = append(ts, now)
	l.hits[key] = ts
	return true
}
