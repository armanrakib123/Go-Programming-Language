//go:build ignore

package main

// ============================================================================
// বিষয়: Distributed Locking (Lease TTL + Fencing Token দিয়ে Split-Brain রোধ)
// ============================================================================
// (খ) FAANG ইন্টারভিউ টিপস (Martin Kleppmann-এর বিখ্যাত সতর্কতা!):
// কেবল Redis `SET NX PX` যথেষ্ট নয়—যদি Client-1 লক নিয়ে দীর্ঘ GC Pause-এ পড়ে
// এবং এর মধ্যে লক expire হয়ে Client-2 লক পায়, তবে Client-1 ফিরে এসে ডেটাবেস
// করাপ্ট করতে পারে! সমাধান: **Monotonic Fencing Token**! ডেটাবেস পুরোনো টোকেনের
// রাইট রিজেক্ট করবে।
//
// (গ) রান করার কমান্ড:
// go run 18_DISTRIBUTED_SYSTEMS/07_Distributed_Locking.go
// ============================================================================

import (
	"fmt"
	"sync"
	"time"
)

type LockManager struct {
	mu       sync.Mutex
	owner    string
	expires  time.Time
	fencing  int64
}

func (l *LockManager) Acquire(client string, ttl time.Duration) (token int64, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.owner != "" && time.Now().Before(l.expires) {
		return 0, false
	}
	l.owner = client
	l.expires = time.Now().Add(ttl)
	l.fencing++
	return l.fencing, true
}

func main() {
	lm := &LockManager{}
	t1, ok1 := lm.Acquire("worker-1", 20*time.Millisecond)
	_, ok2 := lm.Acquire("worker-2", 20*time.Millisecond)
	fmt.Printf("worker-1 ok=%v token=%d | worker-2 immediate ok=%v\n", ok1, t1, ok2)

	time.Sleep(30 * time.Millisecond)
	t3, ok3 := lm.Acquire("worker-2", 20*time.Millisecond)
	fmt.Printf("After TTL expiry -> worker-2 ok=%v token=%d (strictly increasing!)\n", ok3, t3)
}
