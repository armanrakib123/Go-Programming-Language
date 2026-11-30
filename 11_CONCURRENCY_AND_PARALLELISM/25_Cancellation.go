//go:build ignore

package main

// ============================================================================
// বিষয়: Cancellation Propagation (অভিভাবক থেকে সব শিশু goroutine বাতিল করা)
// ============================================================================
// (ক) কী এবং কেন:
// একটি রিকোয়েস্ট ৫টি চাইল্ড goroutine চালালে এবং ক্লায়েন্ট কানেকশন কেটে দিলে
// প্যারেন্ট `cancel()` কল করামাত্র সব চাইল্ড goroutine-এ `<-ctx.Done()` ফায়ার করে।
//
// (গ) রান করার কমান্ড:
// go run 11_CONCURRENCY_AND_PARALLELISM/25_Cancellation.go
// ============================================================================

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func worker(ctx context.Context, id int, wg *sync.WaitGroup) {
	defer wg.Done()
	ticker := time.NewTicker(30 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Worker-%d বন্ধ হচ্ছে (কারণ: %v)\n", id, ctx.Err())
			return
		case t := <-ticker.C:
			fmt.Printf("Worker-%d কাজ করছে (%s)\n", id, t.Format("15:04:05.000"))
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(ctx, i, &wg)
	}

	time.Sleep(80 * time.Millisecond)
	fmt.Println("--- মূল সিস্টেম cancel সিগন্যাল পাঠাচ্ছে ---")
	cancel()

	wg.Wait()
	fmt.Println("সব worker নিরাপদে থেমে গেছে।")
}
