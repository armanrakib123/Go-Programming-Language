//go:build ignore

package main

// ============================================================================
// বিষয়: Fan-In ও Fan-Out Concurrency Pattern
// ============================================================================
// (ক) কী এবং কেন:
// - Fan-Out: একটি ইনপুট চ্যানেল থেকে একাধিক goroutine (worker) সমান্তরালে ডেটা প্রসেস করে।
// - Fan-In:  একাধিক worker-এর আউটপুট চ্যানেলকে একত্রিত করে একটি মাত্র আউটপুট চ্যানেলে আনা হয়।
//
// (খ) FAANG ইন্টারভিউ টিপস:
// - লগ অ্যাগ্রিগেশন, ইমেজ প্রসেসিং, বা মাইক্রোসার্ভিস scatter-gather কোয়েরিতে এই প্যাটার্ন অপরিহার্য।
// - সব producer শেষ হলে WaitGroup দিয়ে merged channel অবশ্যই `close()` করতে হবে, নইলে range লুপ deadlock করবে!
//
// (গ) রান করার কমান্ড:
// go run 11_CONCURRENCY_AND_PARALLELISM/21_Fan_In_Fan_Out.go
// ============================================================================

import (
	"fmt"
	"sync"
)

func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

// Fan-Out worker: প্রতিটি সংখ্যাকে বর্গ করে
func squareWorker(id int, in <-chan int) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for n := range in {
			out <- fmt.Sprintf("Worker-%d: %d^2 = %d", id, n, n*n)
		}
	}()
	return out
}

// Fan-In: একাধিক চ্যানেলকে একটি চ্যানেলে মার্জ করে
func fanIn(channels ...<-chan string) <-chan string {
	var wg sync.WaitGroup
	merged := make(chan string)

	wg.Add(len(channels))
	for _, ch := range channels {
		go func(c <-chan string) {
			defer wg.Done()
			for msg := range c {
				merged <- msg
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(merged)
	}()
	return merged
}

func main() {
	in := generate(1, 2, 3, 4, 5, 6, 7, 8)

	// ৩টি worker একই ইনপুট চ্যানেল শেয়ার করছে (Fan-Out)
	w1 := squareWorker(1, in)
	w2 := squareWorker(2, in)
	w3 := squareWorker(3, in)

	// ৩টি আউটপুট চ্যানেল মার্জ হচ্ছে (Fan-In)
	for res := range fanIn(w1, w2, w3) {
		fmt.Println(res)
	}
}
