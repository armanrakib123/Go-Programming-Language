//go:build ignore

package main

// ============================================================================
// বিষয়: Rate Limiting Middleware (Per-IP Token Bucket)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 13_HTTP_AND_REST_API_DEVELOPMENT/13_Rate_Limiting.go
// ============================================================================

import (
	"fmt"
	"sync"
	"time"
)

type TokenBucket struct {
	mu         sync.Mutex
	tokens     float64
	capacity   float64
	refillRate float64 // tokens per second
	lastRefill time.Time
}

func NewTokenBucket(cap, rate float64) *TokenBucket {
	return &TokenBucket{tokens: cap, capacity: cap, refillRate: rate, lastRefill: time.Now()}
}

func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	now := time.Now()
	tb.tokens += now.Sub(tb.lastRefill).Seconds() * tb.refillRate
	if tb.tokens > tb.capacity {
		tb.tokens = tb.capacity
	}
	tb.lastRefill = now
	if tb.tokens >= 1 {
		tb.tokens--
		return true
	}
	return false
}

func main() {
	tb := NewTokenBucket(2, 1)
	for i := 1; i <= 4; i++ {
		fmt.Printf("Request #%d allowed? %v\n", i, tb.Allow())
	}
}
