package ratelimiter

import (
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	rl := New(2, 1)
	t0 := time.Now()
	if !rl.Allow("u1", t0) || !rl.Allow("u1", t0) || rl.Allow("u1", t0) {
		t.Fatal("burst capacity check failed")
	}
	if !rl.Allow("u1", t0.Add(time.Second)) {
		t.Fatal("refill check failed")
	}
}
