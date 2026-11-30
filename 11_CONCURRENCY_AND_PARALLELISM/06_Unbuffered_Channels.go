//go:build ignore

// ============================================================================
// বিষয়: Unbuffered Channels — Strict Synchronization ও Rendezvous
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/06_Unbuffered_Channels.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - `make(chan T)` (capacity 0) হলো `unbuffered channel`।
//    - এখানে ডেটা জমানোর কোনো জায়গা থাকে না। Sender এবং Receiver উভয়কে একই মুহূর্তে
//      উপস্থিত থাকতে হয় (Rendezvous)।
//    - এটি শুধু ডেটা আদান-প্রদান করে না, বরং দুটি goroutine-এর মধ্যে কঠোর
//      synchronization (happens-before guarantee) নিশ্চিত করে।
//
// ২. কীভাবে কাজ করে:
//    - Sender `ch <- x` করলে সে block হয়ে যায় যতক্ষণ না Receiver `<-ch` করে।
//    - একইভাবে Receiver `<-ch` করলে block থাকে যতক্ষণ না Sender ডেটা পাঠায়।
//    - Go Memory Model অনুযায়ী: Unbuffered channel থেকে receive সম্পন্ন হওয়া
//      (unblock) ঘটে corresponding send সম্পন্ন হওয়ার *আগে* (অর্থাৎ send-এর পরের
//      কোড নিশ্চিতভাবে জানে যে receiver ডেটা পেয়ে গেছে)।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - কখন Unbuffered আর কখন Buffered নেবেন?
//      - Strict handoff বা signal (যেমন `done := make(chan struct{})`) চাইলে -> Unbuffered।
//      - Burst absorb বা decouple করতে চাইলে -> Buffered।

package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== Unbuffered Channel (Rendezvous & Signal) ===")

	// ১. Signal-only unbuffered channel (`chan struct{}`)
	done := make(chan struct{})
	var sharedState string

	go func() {
		fmt.Println("  [Worker] ভারী কাজ করছে...")
		time.Sleep(30 * time.Millisecond)
		sharedState = "প্রস্তুত করা ডেটা" // Happens-before: send-এর আগে লেখা হয়েছে
		fmt.Println("  [Worker] কাজ শেষ, এখন main-কে signal পাঠাবে।")
		done <- struct{}{} // Receiver না আসা পর্যন্ত এখানে অপেক্ষা করবে
		fmt.Println("  [Worker] Signal গৃহীত হয়েছে নিশ্চিত হয়ে প্রস্থান করছে।")
	}()

	fmt.Println("[Main] Worker-এর signal-এর জন্য অপেক্ষা করছে...")
	<-done // Synchronization point
	// Go Memory Model গ্যারান্টি দেয় যে এখানে sharedState পড়লে কোনো data race হবে না!
	fmt.Printf("[Main] Signal পাওয়া গেছে! sharedState = %q\n", sharedState)

	// ২. Ping-Pong Synchronization (দুটি goroutine পালা করে কাজ করবে)
	ball := make(chan int)
	quit := make(chan struct{})

	player := func(name string) {
		for {
			hit, ok := <-ball
			if !ok {
				fmt.Printf("  [%s] খেলা শেষ!\n", name)
				return
			}
			if hit >= 4 {
				close(ball)
				close(quit)
				return
			}
			fmt.Printf("  [%s] বল হিট করল #%d\n", name, hit+1)
			ball <- hit + 1
		}
	}

	go player("Ping")
	go player("Pong")
	ball <- 0 // খেলা শুরু
	<-quit
}
