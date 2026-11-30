//go:build ignore

// ============================================================================
// বিষয়: Worker Pool Pattern — Bounded Concurrency ও Resource নিয়ন্ত্রণ
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/20_Worker_Pool.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - যদি ১০,০০০ টাস্কের জন্য ১০,০০০ goroutine তৈরি করেন, তবে DB connection pool
//      বা downstream API ভেঙে পড়তে পারে এবং memory spike হবে।
//    - **Worker Pool** প্যাটার্নে নির্দিষ্ট সংখ্যক (যেমন N = 4) worker goroutine
//      তৈরি করা হয় যারা একটি shared `jobs` channel থেকে কাজ নেয় এবং `results`
//      channel-এ ফলাফল পাঠায়।
//
// ২. কীভাবে কাজ করে:
//    - `jobs` channel (buffered) -> N workers (`WaitGroup` দ্বারা ট্র্যাককৃত) ->
//      `results` channel।
//    - সব job পাঠানো শেষ হলে `close(jobs)` করা হয়; সব worker শেষ হলে একটি
//      dedicated goroutine `close(results)` করে।
//    - `context.Context` যুক্ত করে যেন যেকোনো সময় graceful cancellation সম্ভব হয়।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - Worker Pool হলো সিস্টেম ডিজাইনে **Backpressure** ও **Rate/Concurrency
//      Limiting**-এর প্রধান হাতিয়ার।

package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Job struct {
	ID      int
	Payload int
}

type Result struct {
	JobID    int
	WorkerID int
	Output   int
	Err      error
}

func startWorkerPool(ctx context.Context, numWorkers int, jobs <-chan Job) <-chan Result {
	results := make(chan Result)
	var wg sync.WaitGroup

	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobs:
					if !ok {
						return // jobs channel বন্ধ হয়ে গেছে
					}
					// কাজের অনুকরণ
					time.Sleep(15 * time.Millisecond)
					select {
					case results <- Result{
						JobID:    job.ID,
						WorkerID: workerID,
						Output:   job.Payload * job.Payload,
					}:
					case <-ctx.Done():
						return
					}
				}
			}
		}(w)
	}

	// সব worker শেষ হলে results channel বন্ধ হবে
	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}

func main() {
	fmt.Println("=== Worker Pool Pattern ডেমো ===")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	const numJobs = 10
	const numWorkers = 3

	jobs := make(chan Job, numJobs)
	results := startWorkerPool(ctx, numWorkers, jobs)

	// Producer: সব কাজ queue-তে পাঠানো
	for i := 1; i <= numJobs; i++ {
		jobs <- Job{ID: i, Payload: i + 1}
	}
	close(jobs)

	// Consumer: ফলাফল সংগ্রহ
	for res := range results {
		fmt.Printf("  Job #%02d (Worker #%d) -> আউটপুট: %d\n",
			res.JobID, res.WorkerID, res.Output)
	}
	fmt.Println("সব কাজ ৩টি Worker-এর মাধ্যমে নিরাপদে সম্পন্ন হয়েছে!")
}
