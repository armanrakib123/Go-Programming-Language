//go:build ignore

// ============================================================================
// বিষয়: sync/atomic — Lock-Free Atomic Operations ও High-Performance Counters
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/15_Atomic_Operations.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - একটি single integer, boolean বা pointer আপডেট করার জন্য পুরো `sync.Mutex`
//      নেওয়া অনেক সময় অপ্রয়োজনীয় overhead তৈরি করে।
//    - `sync/atomic` সরাসরি CPU-এর hardware atomic instructions (যেমন `LOCK XADD`,
//      `CMPXCHG` বা Compare-And-Swap) ব্যবহার করে lock-free ও race-free অপারেশন করে।
//
// ২. কীভাবে কাজ করে:
//    - Go 1.19+ থেকে টাইপ-সেফ এবং alignment-safe `atomic.Int64`, `atomic.Bool`,
//      `atomic.Pointer[T]` ইত্যাদি ব্যবহার করা অনেক সহজ এবং নিরাপদ।
//    - `CompareAndSwap(old, new)` (CAS) হলো lock-free algorithms (যেমন lock-free
//      stack, metrics, config hot-reload)-এর মূল ভিত্তি।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - কখন `atomic` বনাম `Mutex`?
//      - একটি single counter, flag বা config pointer swap করতে -> `atomic`।
//      - একাধিক variable-এর মধ্যে invariant বজায় রাখতে (যেমন account A থেকে টাকা
//        কমে account B-তে যোগ হওয়া) -> `Mutex`! (Atomic দিয়ে দুইটা আলাদা ভেরিয়েবল
//        একসাথে atomic করা যায় না)।

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type ServerConfig struct {
	MaxConnections int
	Version        string
}

func main() {
	fmt.Println("=== sync/atomic Operations ডেমো ===")

	// ১. atomic.Int64 দিয়ে Lock-Free Concurrent Counter
	var requests atomic.Int64
	var wg sync.WaitGroup

	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 1000 {
				requests.Add(1)
			}
		}()
	}
	wg.Wait()
	fmt.Printf("মোট Atomic Requests: %d\n", requests.Load())

	// ২. Compare-And-Swap (CAS) লুপ দিয়ে Safe Maximum আপডেট
	var maxLatency atomic.Int64
	samples := []int64{12, 45, 28, 90, 35}
	for _, sample := range samples {
		for {
			cur := maxLatency.Load()
			if sample <= cur {
				break
			}
			// cur থেকে বদলে sample বসাও — শুধু যদি ইতোমধ্যে অন্য কেউ না বদলে থাকে
			if maxLatency.CompareAndSwap(cur, sample) {
				break
			}
		}
	}
	fmt.Printf("CAS দিয়ে নির্ণীত সর্বোচ্চ Latency: %dms\n", maxLatency.Load())

	// ৩. atomic.Pointer[T] দিয়ে Zero-Downtime Config Hot-Reload
	var cfgPtr atomic.Pointer[ServerConfig]
	cfgPtr.Store(&ServerConfig{MaxConnections: 100, Version: "v1"})
	fmt.Printf("প্রাথমিক Config: %+v\n", *cfgPtr.Load())

	// Hot-reload (নতুন immutable struct তৈরি করে pointer swap)
	cfgPtr.Store(&ServerConfig{MaxConnections: 500, Version: "v2"})
	fmt.Printf("আপডেটেড Config: %+v\n", *cfgPtr.Load())
}
