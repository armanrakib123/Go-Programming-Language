//go:build ignore

// ============================================================================
// বিষয়: Livelocks — সবাই সক্রিয়ভাবে কাজ করছে, তবুও কোনো অগ্রগতি নেই!
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/18_Livelocks.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - **Deadlock**-এ goroutine-গুলো চুপচাপ block হয়ে থাকে। কিন্তু **Livelock**-এ
//      goroutine-গুলো ক্রমাগত একে অপরকে জায়গা ছাড়তে গিয়ে একই state-এ ঘুরতে থাকে
//      — যেমন সরু করিডোরে দুজন মানুষ বারবার একই দিকে সরে যাওয়া ("আগে আপনি যান")!
//    - এতে CPU ১০০% ব্যবহার হতে পারে, কিন্তু কোনো আসল কাজ (progress) হয় না।
//
// ২. কীভাবে কাজ করে (এই ফাইলে bounded demo + সমাধান):
//    - প্রথম ধাপে আমরা bounded iteration (সর্বোচ্চ ৬ বার চেষ্টা) দিয়ে দেখাব কীভাবে
//      Livelock ঘটে (দুজনই সবসময় একসাথে চামচ ছেড়ে দেয়)।
//    - দ্বিতীয় ধাপে **Randomized Backoff / Jitter** অথবা **Priority/Order** ব্যবহার
//      করে কীভাবে Livelock ভাঙা যায় তা দেখানো হয়েছে।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - Distributed systems-এ দুটি microservice একসাথে retry করলে Thundering Herd
//      বা Livelock তৈরি হয়। সমাধান হলো **Exponential Backoff with Full Jitter**!

package main

import (
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

type Hallway struct {
	side atomic.Int32 // 0 = বাম, 1 = ডান
}

func main() {
	fmt.Println("=== Livelocks ডেমো ও সমাধান (<1s নিরাপদ রান) ===")

	// ১. Livelock প্রদর্শনী (Bounded — সর্বোচ্চ ৬টি ধাপ)
	fmt.Println("১. Livelock পরিস্থিতি (দুজনেই একই সাথে দিক বদলাচ্ছে):")
	const maxSteps = 6
	var p1Side, p2Side atomic.Int32
	p1Side.Store(0)
	p2Side.Store(0)

	var barrier sync.WaitGroup
	for step := 1; step <= maxSteps; step++ {
		barrier.Add(2)
		go func() {
			defer barrier.Done()
			p1Side.Store(1 - p1Side.Load()) // ভদ্রতা করে অন্য পাশে সরে গেল
		}()
		go func() {
			defer barrier.Done()
			p2Side.Store(1 - p2Side.Load()) // ওমা! সেও একই দিকে সরে গেল!
		}()
		barrier.Wait()
		fmt.Printf("  ধাপ %d: Alice পাশ=%d, Bob পাশ=%d (আবার মুখোমুখি!)\n",
			step, p1Side.Load(), p2Side.Load())
	}

	// ২. সমাধান: Randomized Jitter / Backoff দিয়ে Livelock ভাঙা
	fmt.Println("\n২. সমাধান (Randomized Jitter দিয়ে সফলভাবে অতিক্রম):")
	rng := rand.New(rand.NewSource(42))
	alice := 0
	bob := 0
	for attempt := 1; attempt <= 20; attempt++ {
		if alice != bob {
			fmt.Printf("  সফল! প্রচেষ্টা #%d-এ তারা আলাদা পাশে চলে গেছে (Alice=%d, Bob=%d)।\n",
				attempt, alice, bob)
			break
		}
		// Jitter: প্রত্যেকে ভিন্ন র‍্যান্ডম সময়ে সিদ্ধান্ত নেবে
		if rng.Intn(2) == 0 {
			alice = 1 - alice
		} else {
			time.Sleep(time.Duration(rng.Intn(3)) * time.Millisecond)
			bob = 1 - bob
		}
	}
}
