//go:build ignore

package main

// ============================================================================
// বিষয়: Producer-Consumer Pattern (বাফার্ড চ্যানেল + মাল্টিপল প্রোডিউসার/কনজিউমার)
// ============================================================================
// (ক) কী এবং কেন:
// Producer ডেটা তৈরি করে বাফার্ড চ্যানেলে রাখে, আর Consumer সমান্তরালে তা কনজিউম করে।
// বাফার্ড চ্যানেল উৎপাদন ও ভোগের গতির পার্থক্য (backpressure) সামলায়।
//
// (গ) রান করার কমান্ড:
// go run 11_CONCURRENCY_AND_PARALLELISM/23_Producer_Consumer.go
// ============================================================================

import (
	"fmt"
	"sync"
)

type Job struct {
	ID      int
	Payload string
}

func main() {
	queue := make(chan Job, 5) // Bounded buffer: ব্যাকপ্রেশার নিয়ন্ত্রণ করে

	var prodWG sync.WaitGroup
	for p := 1; p <= 2; p++ {
		prodWG.Add(1)
		go func(pid int) {
			defer prodWG.Done()
			for i := 1; i <= 3; i++ {
				queue <- Job{ID: pid*10 + i, Payload: fmt.Sprintf("task-from-P%d", pid)}
			}
		}(p)
	}

	// সব producer শেষ হলে queue বন্ধ করা
	go func() {
		prodWG.Wait()
		close(queue)
	}()

	var consWG sync.WaitGroup
	for c := 1; c <= 2; c++ {
		consWG.Add(1)
		go func(cid int) {
			defer consWG.Done()
			for job := range queue {
				fmt.Printf("Consumer-%d প্রসেস করেছে Job#%d (%s)\n", cid, job.ID, job.Payload)
			}
		}(c)
	}

	consWG.Wait()
	fmt.Println("সব কাজ সফলভাবে শেষ হয়েছে।")
}
