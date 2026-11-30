//go:build ignore

// ============================================================================
// বিষয়: Deadlocks — কীভাবে হয় এবং কীভাবে প্রতিরোধ ও উদ্ধার করবেন
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/17_Deadlocks.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - **Deadlock** হলো এমন একটি অবস্থা যেখানে দুই বা ততোধিক goroutine একে
//      অপরের হাতে থাকা resource/lock ছাড়ার জন্য চিরতরে অপেক্ষা করে এবং কেউই
//      সামনে এগোতে পারে না।
//    - Coffman-এর ৪টি শর্ত পূরণ হলে Deadlock হয়:
//      (১) Mutual Exclusion (২) Hold and Wait (৩) No Preemption (৪) Circular Wait।
//
// ২. কীভাবে কাজ করে (এই ফাইলে নিরাপদ ডেমো):
//    - প্রোগ্রাম চিরতরে আটকে না যায় সেজন্য আমরা:
//      ক) `context.WithTimeout` ব্যবহার করে channel-ভিত্তিক deadlock সনাক্ত ও উদ্ধার দেখাব।
//      খ) Lock Ordering (Circular Wait ভেঙে দেওয়া) দিয়ে mutex deadlock সমাধান দেখাব।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - Deadlock সমাধানের সেরা উপায়: **Consistent Lock Ordering**! যেমন দুটি
//      অ্যাকাউন্টের মধ্যে ট্রান্সফার করার সময় সবসময় ছোট `ID`-র অ্যাকাউন্ট আগে লক করুন।

package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Account struct {
	ID      int
	mu      sync.Mutex
	Balance int
}

// transferSafe: Lock Ordering ব্যবহার করে Circular Wait (Deadlock) প্রতিরোধ করে।
func transferSafe(from, to *Account, amount int) {
	first, second := from, to
	if from.ID > to.ID {
		first, second = to, from // সবসময় ছোট ID আগে লক হবে
	}

	first.mu.Lock()
	defer first.mu.Unlock()
	second.mu.Lock()
	defer second.mu.Unlock()

	if from.Balance >= amount {
		from.Balance -= amount
		to.Balance += amount
	}
}

func main() {
	fmt.Println("=== Deadlocks ডেমো ও সমাধান (Safe & Non-Hanging) ===")

	// ১. Simulated Channel Deadlock যা context.WithTimeout দিয়ে নিরাপদে উদ্ধার হয়
	fmt.Println("১. Channel Deadlock Detection via context.WithTimeout:")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()

	chA := make(chan int)
	chB := make(chan int)

	var wg sync.WaitGroup
	wg.Add(2)

	// Goroutine-1: আগে chA-তে পাঠাতে চায়, তারপর chB থেকে পড়তে চায়
	go func() {
		defer wg.Done()
		select {
		case chA <- 1:
		case <-ctx.Done():
			fmt.Println("  [G1] Deadlock এড়ানো গেছে! Timeout-এর কারণে প্রস্থান করছে।")
			return
		}
	}()

	// Goroutine-2: আগে chB-তে পাঠাতে চায়, তারপর chA থেকে পড়তে চায় (Circular wait!)
	go func() {
		defer wg.Done()
		select {
		case chB <- 2:
		case <-ctx.Done():
			fmt.Println("  [G2] Deadlock এড়ানো গেছে! Timeout-এর কারণে প্রস্থান করছে।")
			return
		}
	}()

	wg.Wait()

	// ২. Lock Ordering দিয়ে Deadlock-মুক্ত Concurrent Bank Transfer
	fmt.Println("\n২. Lock Ordering দিয়ে Deadlock-মুক্ত Bank Transfer:")
	acc1 := &Account{ID: 1, Balance: 1000}
	acc2 := &Account{ID: 2, Balance: 1000}

	var txWG sync.WaitGroup
	for range 100 {
		txWG.Add(2)
		go func() {
			defer txWG.Done()
			transferSafe(acc1, acc2, 10)
		}()
		go func() {
			defer txWG.Done()
			transferSafe(acc2, acc1, 10)
		}()
	}
	txWG.Wait()
	fmt.Printf("সফলভাবে সম্পন্ন! Acc1=%d, Acc2=%d (মোট=%d)\n",
		acc1.Balance, acc2.Balance, acc1.Balance+acc2.Balance)
}
