//go:build ignore

// ============================================================================
// বিষয়: Goroutine Lifecycle ও GMP Scheduler মডেল
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/03_Goroutine_Lifecycle.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - প্রতিটি `goroutine` তার জীবনকালে তিনটি প্রধান অবস্থায় (states) থাকে:
//      (১) Runnable: রান হওয়ার জন্য P-এর Local Run Queue বা Global Run Queue-তে অপেক্ষমান।
//      (২) Running: কোনো OS Thread (M) এবং Processor (P)-এর সাথে যুক্ত হয়ে কোড চালাচ্ছে।
//      (৩) Waiting / Blocked: `channel`, `mutex`, `time.Sleep`, বা network/disk I/O-এর
//          জন্য অপেক্ষা করছে (এই অবস্থায় M block না হয়ে অন্য runnable goroutine চালায়!)।
//    - কাজ শেষ হলে অথবা panic-এর পর `runtime.Goexit()` কল হলে goroutine Destroy হয়।
//
// ২. কীভাবে কাজ করে:
//    - এখানে দেখানো হয়েছে:
//      ক) স্বাভাবিক সমাপ্তি (Normal return)
//      খ) `runtime.Goexit()` দিয়ে মাঝপথে goroutine বন্ধ করা (তবুও `defer` চলে!)
//      গ) Blocking operation থেকে wakeup হয়ে lifecycle শেষ করা
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - `runtime.Goexit()` শুধু বর্তমান goroutine-কে terminate করে এবং এর সব
//      deferred function চালায় — এটি পুরো process-কে `os.Exit()`-এর মতো মেরে ফেলে না।
//    - `testing.T.FailNow()` ভেতরে `runtime.Goexit()` ব্যবহার করে! তাই অন্য
//      goroutine-এর ভেতর থেকে `t.Fatal()` কল করা উচিত নয়।

package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func main() {
	fmt.Println("=== Goroutine Lifecycle ডেমো ===")
	var wg sync.WaitGroup

	// ১. স্বাভাবিক Lifecycle: Created -> Runnable -> Running -> Waiting (Sleep) -> Dead
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer fmt.Println("  [G1] Defer চলেছে: Cleanup সম্পন্ন।")
		fmt.Println("  [G1] Running অবস্থায় আছে, এখন 20ms Waiting-এ যাবে...")
		time.Sleep(20 * time.Millisecond)
		fmt.Println("  [G1] আবার Running-এ ফিরে কাজ শেষ করছে।")
	}()

	// ২. runtime.Goexit() ব্যবহার করে Early Exit (তবে defer অবশ্যই চলবে)
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer fmt.Println("  [G2] Defer চলেছে: Goexit-এর পরেও cleanup মিস হয়নি!")
		fmt.Println("  [G2] কাজ শুরু করেছে, এখন runtime.Goexit() কল করবে...")
		runtime.Goexit()
		// নিচের লাইন কখনোই execute হবে না
		fmt.Println("  [G2] এটি প্রিন্ট হবে না।")
	}()

	// ৩. Channel Blocking ও Wakeup Lifecycle
	ch := make(chan string)
	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Println("  [G3] Channel থেকে ডেটার জন্য Blocked/Waiting অবস্থায় আছে...")
		msg := <-ch // এখানে G3 park হয়ে যাবে, কোনো CPU নষ্ট করবে না
		fmt.Printf("  [G3] Wakeup হয়েছে! প্রাপ্ত ডেটা: %q\n", msg)
	}()

	time.Sleep(30 * time.Millisecond)
	ch <- "Wakeup Signal"

	wg.Wait()
	fmt.Println("সব Goroutine তাদের Lifecycle নিরাপদে সম্পন্ন করেছে।")
}
