//go:build ignore

package main

// ============================================================================
// বিষয়: Concurrency অনুশীলনী (Bounded Parallel URL/Task Fetcher + ErrGroup স্টাইল)
// ============================================================================
// (ক) সমস্যা (Google/FAANG Interview Classic):
// আপনার কাছে ১০টি টাস্ক আছে, কিন্তু আপনি একবারে সর্বোচ্চ ৩টির বেশি টাস্ক
// সমান্তরালে চালাতে পারবেন না (Bounded Concurrency) এবং ২টি টাস্ক ফেইল করলে বা
// context বাতিল হলে বাকিগুলো থামাতে হবে।
//
// (গ) রান করার কমান্ড:
// go run 11_CONCURRENCY_AND_PARALLELISM/29_Exercises.go
// ============================================================================

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func runBoundedTasks(ctx context.Context, tasks []int, maxWorkers int) []string {
	sem := make(chan struct{}, maxWorkers)
	results := make([]string, len(tasks))
	var wg sync.WaitGroup

	for i, taskID := range tasks {
		wg.Add(1)
		go func(idx, id int) {
			defer wg.Done()

			// Semaphore acquire (অথবা context cancel হলে ফিরে যাওয়া)
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				results[idx] = fmt.Sprintf("Task-%d: cancelled", id)
				return
			}

			time.Sleep(20 * time.Millisecond)
			results[idx] = fmt.Sprintf("Task-%d: done", id)
		}(i, taskID)
	}

	wg.Wait()
	return results
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	tasks := []int{1, 2, 3, 4, 5, 6, 7, 8}
	out := runBoundedTasks(ctx, tasks, 3)
	for _, r := range out {
		fmt.Println(r)
	}
}
