//go:build ignore

package main

// ============================================================================
// বিষয়: Idempotency (`Idempotency-Key` দিয়ে ডাবল পেমেন্ট প্রতিরোধ)
// ============================================================================
// (ক) কী এবং কেন:
// পেমেন্ট API-তে ক্লায়েন্ট নেটওয়ার্ক ফেইলের পর একই `POST /pay` দুইবার পাঠালে যেন
// দুইবার টাকা না কাটে, সেজন্য `Idempotency-Key` হেডার ক্যাশ করা হয় (Stripe প্যাটার্ন)।
//
// (গ) রান করার কমান্ড:
// go run 13_HTTP_AND_REST_API_DEVELOPMENT/14_Idempotency.go
// ============================================================================

import (
	"fmt"
	"sync"
)

type IdempotencyStore struct {
	mu    sync.Mutex
	cache map[string]string
}

func (s *IdempotencyStore) Execute(key string, fn func() string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if res, ok := s.cache[key]; ok {
		return res, true // cached replay
	}
	res := fn()
	s.cache[key] = res
	return res, false
}

func main() {
	store := &IdempotencyStore{cache: make(map[string]string)}
	charges := 0
	pay := func() string {
		charges++
		return fmt.Sprintf("charge_tx_%d", charges)
	}

	r1, replay1 := store.Execute("idem-xyz-1", pay)
	r2, replay2 := store.Execute("idem-xyz-1", pay)
	fmt.Printf("Call1: %s (replay=%v) | Call2: %s (replay=%v) | Total real charges=%d\n",
		r1, replay1, r2, replay2, charges)
}
