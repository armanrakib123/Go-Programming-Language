//go:build ignore

// ============================================================================
// বিষয়: sync.Cond — Condition Variable দিয়ে Event Notification
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/14_Cond.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - `sync.Cond` হলো এমন একটি synchronization primitive যেখানে এক বা একাধিক
//      goroutine কোনো একটি শর্ত (condition) সত্য হওয়ার জন্য অপেক্ষা করে
//      (`cond.Wait()`), এবং অবস্থা পরিবর্তন হলে অন্য goroutine তাদের জাগিয়ে দেয়
//      (`cond.Signal()` বা `cond.Broadcast()`)।
//    - এটি সাধারণ busy-waiting (`for !ready {}`) থেকে CPU বাঁচায়।
//
// ২. কীভাবে কাজ করে:
//    - `cond := sync.NewCond(&mu)`
//    - অপেক্ষাকারী goroutine সবসময় `cond.L.Lock()` নিয়ে **`for !condition` লুপের
//      ভেতর** `cond.Wait()` কল করে! (`Wait()` ভেতরে lock ছেড়ে sleep করে এবং wakeup
//      হলে আবার lock নিয়ে ফিরে আসে)।
//    - `cond.Signal()`: অপেক্ষমান ১টি goroutine-কে জাগায়।
//    - `cond.Broadcast()`: অপেক্ষমান **সবগুলো** goroutine-কে একসাথে জাগায়।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - `if !condition { cond.Wait() }` লেখা কেন ভুল? কারণ Spurious wakeup বা
//      অন্য goroutine আগেই condition পরিবর্তন করে ফেলতে পারে — তাই সবসময় `for`
//      লুপে শর্ত পুনরায় যাচাই করতে হয়!
//    - Go-তে বেশিরভাগ ক্ষেত্রে `channel` দিয়েই কাজ হয়, তবে Bounded Blocking Queue
//      বা "একসাথে N জনকে বারবার Broadcast" করার ক্ষেত্রে `sync.Cond` অনন্য।

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("=== sync.Cond (Signal & Broadcast) ডেমো ===")

	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	ready := false

	var wg sync.WaitGroup

	// ৩টি Worker অপেক্ষা করবে যতক্ষণ না ready == true হয়
	for id := 1; id <= 3; id++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			cond.L.Lock()
			for !ready { // অবশ্যই for loop ব্যবহার করতে হবে
				fmt.Printf("  [Worker #%d] শর্তের অপেক্ষায় ঘুমিয়ে পড়েছে...\n", workerID)
				cond.Wait()
			}
			cond.L.Unlock()
			fmt.Printf("  [Worker #%d] জেগে উঠেছে ও কাজ শুরু করেছে!\n", workerID)
		}(id)
	}

	time.Sleep(30 * time.Millisecond)

	// শর্ত সত্য করে সব worker-কে একসাথে Broadcast করা হচ্ছে
	cond.L.Lock()
	ready = true
	fmt.Println("[Main] ডেটা প্রস্তুত! এখন Broadcast() পাঠানো হচ্ছে...")
	cond.Broadcast()
	cond.L.Unlock()

	wg.Wait()
	fmt.Println("সব Worker সফলভাবে সম্পন্ন হয়েছে।")
}
