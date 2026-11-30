//go:build ignore

// ============================================================================
// বিষয়: Channel Closing ও Comma-Ok Idiom
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/09_Channel_Closing.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - Receiver-কে বোঝাতে যে "আর কোনো ডেটা আসবে না", sender `close(ch)` কল করে।
//    - অনেকগুলো goroutine একটি channel থেকে broadcast signal পেতে চাইলে
//      `close(done)` কল করাই Go-এর সবচেয়ে idiomatic উপায় (কারণ closed channel
//      সবসময় সবার জন্য সাথে সাথে zero-value রিটার্ন করে)।
//
// ২. কীভাবে কাজ করে:
//    - `val, ok := <-ch`: `ok == true` মানে ডেটা channel থেকেই এসেছে; `ok == false`
//      মানে channel বন্ধ (closed) এবং buffer-ও খালি।
//    - `for val := range ch` স্বয়ংক্রিয়ভাবে channel বন্ধ হওয়া পর্যন্ত loop চালায়।
//    - Multiple senders থাকলে কেউ একা `close(ch)` করতে পারে না; এক্ষেত্রে
//      `sync.WaitGroup` দিয়ে সব sender শেষ হলে একটি coordinator goroutine close করে।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - প্রশ্ন: "সব সময় কি channel close করা বাধ্যতামূলক?"
//      উত্তর: না! Garbage collector অব্যবহৃত channel পরিষ্কার করে দেয়। `close()` কেবল
//      তখনই দরকার যখন receiver-কে stream শেষ হওয়ার সংকেত দিতে হয় (যেমন `range` loop ভাঙতে)।

package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("=== Channel Closing ও Broadcast ডেমো ===")

	// ১. Comma-ok idiom এবং range loop
	stream := make(chan int, 3)
	stream <- 10
	stream <- 20
	stream <- 30
	close(stream) // Buffered ডেটা থাকা অবস্থাতেই close করা যায়; আগে buffer খালি হবে

	for {
		val, ok := <-stream
		if !ok {
			fmt.Println("  Stream বন্ধ হয়ে গেছে (ok == false)।")
			break
		}
		fmt.Printf("  পড়া হয়েছে: %d (ok=%v)\n", val, ok)
	}

	// ২. Multiple Senders থাকলে নিরাপদে Channel Close করার পদ্ধতি
	jobs := make(chan string)
	var senderWG sync.WaitGroup

	for s := 1; s <= 3; s++ {
		senderWG.Add(1)
		go func(id int) {
			defer senderWG.Done()
			jobs <- fmt.Sprintf("Sender-%d এর ডেটা", id)
		}(s)
	}

	// Coordinator goroutine: সব sender শেষ হলে channel বন্ধ করবে
	go func() {
		senderWG.Wait()
		close(jobs)
	}()

	for msg := range jobs {
		fmt.Println("  গৃহীত:", msg)
	}

	// ৩. Broadcast Signal (একটি close দিয়ে সব listener-কে থামানো)
	stopSignal := make(chan struct{})
	var listenerWG sync.WaitGroup
	for i := 1; i <= 3; i++ {
		listenerWG.Add(1)
		go func(id int) {
			defer listenerWG.Done()
			<-stopSignal // Close না হওয়া পর্যন্ত block থাকবে
			fmt.Printf("  [Listener #%d] Broadcast stop signal পেয়েছে!\n", id)
		}(i)
	}
	close(stopSignal) // সব listener একসাথে জাগবে!
	listenerWG.Wait()
}
