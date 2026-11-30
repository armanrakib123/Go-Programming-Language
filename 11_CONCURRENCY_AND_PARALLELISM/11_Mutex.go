//go:build ignore

// ============================================================================
// বিষয়: sync.Mutex — Shared State সুরক্ষায় Mutual Exclusion Lock
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/11_Mutex.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - যখন একাধিক `goroutine` একই shared memory (যেমন struct field, map, বা
//      slice) একসাথে পড়া ও পরিবর্তন (read + write) করে, তখন Data Race ঘটে।
//    - `sync.Mutex` (Mutual Exclusion) নিশ্চিত করে যে একটি critical section-এ
//      একই সময়ে সর্বোচ্চ একটি `goroutine` প্রবেশ করতে পারবে।
//
// ২. কীভাবে কাজ করে:
//    - `mu.Lock()` দিয়ে lock দখল করা হয় এবং `defer mu.Unlock()` দিয়ে ফাংশন
//      শেষ হওয়ামাত্র (বা panic হলেও) lock মুক্ত করা হয়।
//    - Best Practice: `Mutex`-কে যে data-কে সে protect করে তার ঠিক ওপরে একই
//      struct-এর ভেতর embed অথবা field হিসেবে রাখুন।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - Go-এর `sync.Mutex` **reentrant নয়**! অর্থাৎ একই goroutine পরপর দুবার
//      `mu.Lock()` কল করলে সাথে সাথে **deadlock** হয়ে যাবে।
//    - Critical section যতটা সম্ভব ছোট রাখুন (যেমন HTTP call বা `time.Sleep`
//      lock ধরে রেখে কখনোই করবেন না)।

package main

import (
	"fmt"
	"sync"
)

// SafeCounter একটি thread-safe অ্যাকাউন্ট ব্যালেন্স বা কাউন্টার।
type SafeCounter struct {
	mu    sync.Mutex
	value int
}

func (c *SafeCounter) Increment(delta int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value += delta
}

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

func main() {
	fmt.Println("=== sync.Mutex ডেমো ===")

	counter := &SafeCounter{}
	var wg sync.WaitGroup

	const goroutines = 100
	const incrementsPerGoroutine = 1000

	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range incrementsPerGoroutine {
				counter.Increment(1)
			}
		}()
	}

	wg.Wait()
	expected := goroutines * incrementsPerGoroutine
	fmt.Printf("প্রত্যাশিত মান: %d, প্রাপ্ত মান: %d (শতভাগ নির্ভুল!)\n", expected, counter.Value())
}
