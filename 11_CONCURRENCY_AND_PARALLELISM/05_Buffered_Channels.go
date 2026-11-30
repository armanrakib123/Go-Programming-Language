//go:build ignore

// ============================================================================
// বিষয়: Buffered Channels — Asynchronous Queue ও Backpressure নিয়ন্ত্রণ
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/05_Buffered_Channels.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - `make(chan T, N)` হলো N capacity-র একটি `buffered channel`।
//    - Buffer পূর্ণ না হওয়া পর্যন্ত sender block হয় না! আবার buffer খালি না হওয়া
//      পর্যন্ত receiver দ্রুত ডেটা নিতে পারে।
//    - Producer ও Consumer-এর কাজের গতি আলাদা হলে burst traffic সামলাতে এবং
//      bounded concurrency (যেমন Semaphore pattern) বানাতে এটি দারুণ কার্যকর।
//
// ২. কীভাবে কাজ করে:
//    - Capacity = 3 হলে প্রথম ৩টি send কোনো receiver ছাড়াই সফল হয়।
//    - ৪র্থ send করতে গেলে buffer পূর্ণ থাকায় sender block হবে যতক্ষণ না কেউ
//      একটি element read করে।
//    - `buffered channel` ব্যবহার করে আমরা Max Concurrent Workers সীমিত (Semaphore) করতে পারি।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - "অতিরিক্ত বড় buffer দিলে পারফরম্যান্স বাড়ে" — এটি একটি ভুল ধারণা! এতে
//      memory নষ্ট হয় এবং backpressure দেরিতে কাজ করে। Queue size সবসময় পরিমাপ
//      করে (benchmarking) নির্ধারণ করা উচিত।

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("=== Buffered Channels ডেমো ===")

	// ১. Capacity 3 বিশিষ্ট buffered channel
	buf := make(chan string, 3)
	buf <- "প্রথম"
	buf <- "দ্বিতীয়"
	buf <- "তৃতীয়"

	fmt.Printf("Buffer অবস্থা -> len: %d, cap: %d\n", len(buf), cap(buf))
	fmt.Println("রিড করা হচ্ছে:", <-buf)
	fmt.Println("রিড করা হচ্ছে:", <-buf)
	fmt.Println("রিড করা হচ্ছে:", <-buf)
	fmt.Printf("সব রিড শেষে -> len: %d, cap: %d\n\n", len(buf), cap(buf))

	// ২. বাস্তব ব্যবহার: Buffered Channel দিয়ে Counting Semaphore (সর্বোচ্চ ২টি কাজ একসাথে)
	fmt.Println("Semaphore Pattern (সর্বোচ্চ ২টি Goroutine একসাথে চলবে):")
	const maxConcurrent = 2
	sem := make(chan struct{}, maxConcurrent) // struct{} কোন extra memory নেয় না (0 bytes)
	var wg sync.WaitGroup

	for jobID := 1; jobID <= 5; jobID++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			sem <- struct{}{}        // Token নেওয়া হলো (Acquire)
			defer func() { <-sem }() // কাজ শেষে Token ফেরত দেওয়া হলো (Release)

			fmt.Printf("  [Job #%d] শুরু (চলমান স্লট: %d/%d)\n", id, len(sem), cap(sem))
			time.Sleep(25 * time.Millisecond)
			fmt.Printf("  [Job #%d] শেষ\n", id)
		}(jobID)
	}
	wg.Wait()
}
