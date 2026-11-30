//go:build ignore

// ============================================================================
// বিষয়: Concurrency বনাম Parallelism — মৌলিক ধারণা (Concurrency Basics)
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/01_Concurrency_Basics.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - Concurrency (সমসাময়িকতা): একসাথে অনেকগুলো কাজের গঠন বা ডিজাইন করা
//      ("Dealing with lots of things at once" — Rob Pike)। একটি single CPU core-এও
//      context switching-এর মাধ্যমে concurrent execution সম্ভব।
//    - Parallelism (সমান্তরালতা): একসাথে অনেকগুলো কাজ সত্যিকার অর্থে একই সময়ে চালানো
//      ("Doing lots of things at once")। এর জন্য একাধিক CPU core প্রয়োজন।
//    - Go-এর মটো: "Do not communicate by sharing memory; instead, share memory
//      by communicating."
//
// ২. কীভাবে কাজ করে:
//    - `runtime.NumCPU()` সিস্টেমের logical CPU সংখ্যা জানায়।
//    - `runtime.GOMAXPROCS(n)` Go scheduler (GMP model) সর্বোচ্চ কতগুলো OS thread-এ
//      একসাথে Go code চালাবে তা নির্ধারণ করে (Go 1.5+ থেকে default হলো NumCPU)।
//    - Sequential বনাম Concurrent execution সময় তুলনা করে এখানে দেখানো হয়েছে।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - ইন্টারভিউয়ে প্রায়ই জিজ্ঞেস করে: "Concurrency আর Parallelism-এর পার্থক্য কী?"
//      উত্তর: Concurrency হলো program-এর structure (composition of independently
//      executing computations), আর Parallelism হলো execution-এর property।
//    - Go-এর GMP মডেল (G = Goroutine, M = Machine/OS Thread, P = Processor/Context)
//      অবশ্যই জানতে হবে। প্রতিটি `goroutine` শুরু হয় মাত্র ~2 KB stack নিয়ে।

package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// simulatedWork একটি I/O-bound বা CPU-bound কাজ অনুকরণ করে।
func simulatedWork(id int, d time.Duration) {
	// বাস্তব প্রোডাকশনে এখানে DB query, HTTP call বা computation থাকে।
	time.Sleep(d)
	fmt.Printf("  [কাজ #%d] সম্পন্ন হয়েছে (সময় লেগেছে: %v)\n", id, d)
}

func main() {
	fmt.Println("=== Go Concurrency বনাম Parallelism ===")
	fmt.Printf("Logical CPUs (NumCPU): %d\n", runtime.NumCPU())
	fmt.Printf("বর্তমান GOMAXPROCS: %d\n\n", runtime.GOMAXPROCS(0))

	const taskCount = 4
	const taskDuration = 60 * time.Millisecond

	// ধাপ ১: Sequential Execution (একটার পর একটা কাজ)
	fmt.Println("১. Sequential Execution শুরু:")
	seqStart := time.Now()
	for i := 1; i <= taskCount; i++ {
		simulatedWork(i, taskDuration)
	}
	fmt.Printf("Sequential মোট সময়: %v\n\n", time.Since(seqStart).Round(time.Millisecond))

	// ধাপ ২: Concurrent Execution (`go` keyword + `sync.WaitGroup`)
	// সবগুলো কাজ একসাথে শুরু হবে, তাই মোট সময় ~60ms-এর কাছাকাছি হবে (240ms নয়)।
	fmt.Println("২. Concurrent Execution শুরু:")
	concStart := time.Now()
	var wg sync.WaitGroup
	for i := 1; i <= taskCount; i++ {
		wg.Add(1)
		go func(taskID int) {
			defer wg.Done()
			simulatedWork(taskID, taskDuration)
		}(i)
	}
	wg.Wait()
	fmt.Printf("Concurrent মোট সময়: %v\n\n", time.Since(concStart).Round(time.Millisecond))

	// ধাপ ৩: GOMAXPROCS(1) দিয়ে Single-Core Concurrency বনাম Multi-Core Parallelism
	prevProcs := runtime.GOMAXPROCS(1)
	fmt.Printf("৩. GOMAXPROCS=1 সেট করা হলো (আগের মান ছিল %d) — এখন শুধু Concurrency, Parallelism নয়।\n", prevProcs)
	runtime.GOMAXPROCS(prevProcs)
	fmt.Printf("আবার GOMAXPROCS=%d ফিরিয়ে আনা হলো।\n", runtime.GOMAXPROCS(0))
}
