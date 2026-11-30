//go:build ignore

// ============================================================================
// বিষয়: sync.WaitGroup — একাধিক Goroutine শেষ হওয়ার জন্য অপেক্ষা করা
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/10_WaitGroup.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - `sync.WaitGroup` একটি thread-safe counter হিসেবে কাজ করে। এটি দিয়ে
//      একগুচ্ছ `goroutine`-এর সবগুলো কাজ শেষ হওয়া পর্যন্ত অপেক্ষা করা হয়।
//    - ফলাফল ফেরত পাওয়ার দরকার না থাকলে (অথবা ফলাফল slice/channel-এ জমা হলে)
//      `WaitGroup` সবচেয়ে পরিষ্কার সমাধান।
//
// ২. কীভাবে কাজ করে:
//    - `wg.Add(n)`: `go` statement-এর **আগে** counter বাড়াতে হয়! (ভেতরে `Add`
//      করলে race condition হতে পারে এবং `Wait()` আগেই রিটার্ন করতে পারে)।
//    - `defer wg.Done()`: goroutine শুরুতেই `defer` দিয়ে লিখুন যাতে panic হলেও
//      counter কমে যায়।
//    - `wg.Wait()`: counter ০ না হওয়া পর্যন্ত caller-কে block করে রাখে।
//    - Go 1.25+ এ `wg.Go(func() { ... })` helper এসেছে যা `Add(1)` ও `defer Done()`
//      স্বয়ংক্রিয়ভাবে করে! (আমরা নিচে দুটোই দেখাব)।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - `sync.WaitGroup` কখনো value হিসেবে copy করবেন না (`func foo(wg sync.WaitGroup)` ভুল!)।
//      সবসময় pointer (`*sync.WaitGroup`) পাস করুন, নইলে `noCopy` warning ও deadlock হবে।

package main

import (
	"fmt"
	"sync"
	"time"
)

func fetchEndpoint(name string, delay time.Duration, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(delay)
	results <- fmt.Sprintf("%s -> 200 OK (%v)", name, delay)
}

func main() {
	fmt.Println("=== sync.WaitGroup ডেমো ===")

	var wg sync.WaitGroup
	endpoints := []struct {
		name  string
		delay time.Duration
	}{
		{"/users", 25 * time.Millisecond},
		{"/orders", 40 * time.Millisecond},
		{"/payments", 15 * time.Millisecond},
	}

	results := make(chan string, len(endpoints))

	// ১. ক্লাসিক Add + defer Done প্যাটার্ন
	for _, ep := range endpoints {
		wg.Add(1) // অবশ্যই go-এর আগে
		go fetchEndpoint(ep.name, ep.delay, results, &wg)
	}

	wg.Wait()
	close(results)

	for r := range results {
		fmt.Println("  ফলাফল:", r)
	}

	// ২. Go 1.25+ এর আধুনিক `wg.Go(...)` প্যাটার্ন
	fmt.Println("\nGo 1.25+ wg.Go() ব্যবহার:")
	var wg2 sync.WaitGroup
	for i := 1; i <= 3; i++ {
		id := i
		wg2.Go(func() {
			fmt.Printf("  [wg.Go #%d] নিরাপদে সম্পন্ন!\n", id)
		})
	}
	wg2.Wait()
}
