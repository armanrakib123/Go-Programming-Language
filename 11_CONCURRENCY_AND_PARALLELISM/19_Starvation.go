//go:build ignore

// ============================================================================
// বিষয়: Starvation (Resource অনাহার) — কীভাবে হয় ও কীভাবে Fair সমাধান করবেন
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/19_Starvation.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - **Starvation** তখন হয় যখন কোনো একটি "লোভী" (greedy) goroutine বারবার
//      resource/lock দখল করে রাখে এবং অন্য একটি "ভদ্র" (polite) বা কম
//      অগ্রাধিকারের goroutine কখনোই বা খুব কম কাজ করার সুযোগ পায়।
//
// ২. কীভাবে কাজ করে (Bounded Time Window ডেমো):
//    - এখানে `GreedyWorker` পুরো কাজ জুড়ে `lock` ধরে রাখে, আর `PoliteWorker`
//      বিনয়ীভাবে ছোট ছোট অংশে lock নেয়। ১২০ms সময়ের মধ্যে GreedyWorker-ই বেশি
//      কাজ করে ফেলবে (Starvation)।
//    - এরপর **Fair Channel Queue / Bounded Critical Section** ব্যবহার করে দেখাব
//      কীভাবে দুটি worker-ই সমান সুযোগ পায়।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - Go-এর `sync.Mutex`-এ দুটি মোড আছে: **Normal Mode** (throughput-এর জন্য
//      নতুন আসা goroutine-কে কিছুটা সুবিধা দেয়) এবং **Starvation Mode** (কোনো
//      goroutine 1ms-এর বেশি wait করলে mutex সরাসরি FIFO হ্যান্ডঅফ করে)।

package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("=== Starvation ডেমো ও Fair সমাধান ===")

	// ১. Starvation প্রদর্শনী (120ms-এর মধ্যে Greedy বনাম Polite worker)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()

	var sharedLock sync.Mutex
	var greedyCount, politeCount int
	var wg sync.WaitGroup

	// Greedy Worker: একবারে লম্বা সময় ধরে Lock দখল করে রাখে
	wg.Add(1)
	go func() {
		defer wg.Done()
		for ctx.Err() == nil {
			sharedLock.Lock()
			time.Sleep(15 * time.Millisecond) // পুরো কাজের সময় lock ধরে রেখেছে!
			greedyCount++
			sharedLock.Unlock()
		}
	}()

	// Polite Worker: প্রতি ধাপে অল্প সময়ের জন্য Lock নেয় (৩ বার আলাদা lock)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for ctx.Err() == nil {
			for range 3 {
				sharedLock.Lock()
				time.Sleep(2 * time.Millisecond)
				sharedLock.Unlock()
			}
			politeCount++
		}
	}()

	wg.Wait()
	fmt.Printf("১. Starvation ফলাফল (120ms-এ): Greedy কাজ=%d, Polite কাজ=%d\n",
		greedyCount, politeCount)

	// ২. সমাধান: Fair Round-Robin Channel Scheduling (প্রতি worker পালা করে সুযোগ পায়)
	fmt.Println("\n২. সমাধান (Channel-ভিত্তিক Fair Turn Taking):")
	turnA := make(chan struct{}, 1)
	turnB := make(chan struct{}, 1)
	var fairA, fairB int
	var fairWG sync.WaitGroup

	turnA <- struct{}{} // শুরুতে Worker A-র পালা
	const rounds = 5

	fairWG.Add(2)
	go func() {
		defer fairWG.Done()
		for range rounds {
			<-turnA
			fairA++
			turnB <- struct{}{}
		}
	}()
	go func() {
		defer fairWG.Done()
		for range rounds {
			<-turnB
			fairB++
			turnA <- struct{}{}
		}
	}()
	fairWG.Wait()
	fmt.Printf("Fair Scheduling ফলাফল: Worker-A=%d, Worker-B=%d (শতভাগ সমান!)\n",
		fairA, fairB)
}
