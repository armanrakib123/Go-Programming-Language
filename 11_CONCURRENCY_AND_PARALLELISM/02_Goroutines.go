//go:build ignore

// ============================================================================
// বিষয়: Goroutines — হালকা ওজনের Concurrent Execution Unit
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/02_Goroutines.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - `goroutine` হলো Go runtime দ্বারা পরিচালিত হালকা ওজনের (lightweight)
//      execution thread। OS thread তৈরি করতে ~1-2 MB memory লাগে, কিন্তু একটি
//      `goroutine` মাত্র ~2 KB stack নিয়ে শুরু হয় এবং প্রয়োজন অনুযায়ী grow/shrink করে।
//    - একটি Go প্রোগ্রামে সহজেই লক্ষ লক্ষ `goroutine` চালানো সম্ভব।
//
// ২. কীভাবে কাজ করে:
//    - যেকোনো ফাংশন কলের আগে `go` কীওয়ার্ড বসালেই সেটি নতুন `goroutine`-এ চলে।
//    - Go 1.22+ ভার্সনে `for` loop variable প্রতিটি iteration-এ নতুনভাবে bind হয়,
//      তবে পুরোনো ভার্সন বা closure capture-এর স্পষ্টতার জন্য parameter pass করা
//      ভালো অভ্যাস।
//    - `runtime.NumGoroutine()` বর্তমানে সক্রিয় goroutine-এর সংখ্যা রিটার্ন করে।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - `main()` ফাংশন নিজেও একটি `goroutine`। `main()` রিটার্ন করলে অন্য সব
//      `goroutine` শেষ হওয়ার অপেক্ষা না করেই প্রোগ্রাম বন্ধ হয়ে যায়!
//    - Go scheduler হলো M:N scheduler (M সংখ্যক goroutine, N সংখ্যক OS thread-এ
//      multiplexed হয়) এবং Go 1.14 থেকে এটি asynchronous preemption সাপোর্ট করে।

package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func printMessage(sender string, count int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i <= count; i++ {
		fmt.Printf("  [%s] মেসেজ #%d\n", sender, i)
		// runtime.Gosched() বর্তমান goroutine-কে স্বেচ্ছায় CPU ছেড়ে দিতে বলে,
		// যাতে অন্য goroutine-ও চলার সুযোগ পায় (educational demo)।
		runtime.Gosched()
	}
}

func main() {
	fmt.Println("=== Goroutines ডেমো ===")
	fmt.Printf("শুরুতে সক্রিয় Goroutine সংখ্যা: %d\n", runtime.NumGoroutine())

	var wg sync.WaitGroup

	// Named function দিয়ে goroutine চালু করা
	wg.Add(2)
	go printMessage("Worker-A", 3, &wg)
	go printMessage("Worker-B", 3, &wg)

	// Anonymous function (closure) দিয়ে goroutine চালু করা
	wg.Add(1)
	go func(msg string) {
		defer wg.Done()
		time.Sleep(10 * time.Millisecond)
		fmt.Printf("  [Anonymous] প্রাপ্ত: %s\n", msg)
	}("হ্যালো Go 1.26!")

	fmt.Printf("চালু অবস্থায় সক্রিয় Goroutine সংখ্যা: %d\n", runtime.NumGoroutine())

	// সব goroutine শেষ না হওয়া পর্যন্ত main goroutine অপেক্ষা করবে
	wg.Wait()

	// অনেকগুলো lightweight goroutine একসাথে চালানোর প্রমাণ
	const many = 1000
	var countWg sync.WaitGroup
	countWg.Add(many)
	start := time.Now()
	for i := range many {
		go func(id int) {
			defer countWg.Done()
			_ = id * id // সামান্য কাজ
		}(i)
	}
	countWg.Wait()
	fmt.Printf("%d টি goroutine তৈরি ও সম্পন্ন হতে সময় লেগেছে: %v\n", many, time.Since(start))
	fmt.Printf("শেষে সক্রিয় Goroutine সংখ্যা: %d\n", runtime.NumGoroutine())
}
