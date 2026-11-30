//go:build ignore

// ============================================================================
// বিষয়: Select Statement — একাধিক Channel Multiplexing ও Timeout হ্যান্ডলিং
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/08_Select_Statement.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - `select` হলো channel-গুলোর জন্য `switch` statement-এর মতো। এটি একই সাথে
//      একাধিক channel operation-এর (send বা receive) জন্য অপেক্ষা করতে পারে।
//    - যেকোনো একটি case ready হলে সেটি চলে; একাধিক case একসাথে ready থাকলে
//      Go runtime **random (uniform)** ভাবে একটি বেছে নেয় (starvation এড়াতে)।
//
// ২. কীভাবে কাজ করে:
//    - `default:` case থাকলে `select` non-blocking হয়ে যায় (অর্থাৎ কোনো channel
//      ready না থাকলে সাথে সাথে `default` চলে)।
//    - `time.After(d)` ব্যবহার করে সহজেই operation timeout দেওয়া যায়।
//    - Loop-এর ভেতর `time.After` দিলে প্রতি iteration-এ নতুন timer তৈরি হয় (leak
//      হতে পারে), তাই `time.NewTimer` ব্যবহার করে `defer timer.Stop()` করা ভালো।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - `select`-এ কোনো `case` অস্থায়ীভাবে বন্ধ (disable) করতে চাইলে সেই channel
//      variable-টিকে `nil` করে দিন! কারণ `nil` channel-এ communication কখনো
//      ready হয় না, তাই `select` ওই case-টি উপেক্ষা করে।

package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== Select Statement ডেমো ===")

	ch1 := make(chan string, 1)
	ch2 := make(chan string, 1)

	go func() {
		time.Sleep(20 * time.Millisecond)
		ch1 <- "Service-A থেকে উত্তর"
	}()

	go func() {
		time.Sleep(45 * time.Millisecond)
		ch2 <- "Service-B থেকে উত্তর"
	}()

	// ১. দুটি service থেকে উত্তর গ্রহণ ও timeout নিরাপত্তা
	timeout := time.NewTimer(150 * time.Millisecond)
	defer timeout.Stop()

	received := 0
	for received < 2 {
		select {
		case msg1 := <-ch1:
			fmt.Println("  প্রাপ্ত (ch1):", msg1)
			ch1 = nil // এই case-টি disable করা হলো
			received++
		case msg2 := <-ch2:
			fmt.Println("  প্রাপ্ত (ch2):", msg2)
			ch2 = nil
			received++
		case <-timeout.C:
			fmt.Println("  সতর্কতা: Timeout হয়ে গেছে!")
			return
		}
	}

	// ২. Non-blocking select (`default` case সহ)
	nonBlock := make(chan int, 1)
	select {
	case val := <-nonBlock:
		fmt.Println("পাওয়া গেছে:", val)
	default:
		fmt.Println("Non-blocking check: এখন channel-এ কোনো ডেটা নেই, তাই আটকে থাকিনি!")
	}

	// ৩. একাধিক case ready থাকলে random selection
	a := make(chan string, 1)
	b := make(chan string, 1)
	a <- "A"
	b <- "B"
	select {
	case v := <-a:
		fmt.Println("Random select জিতেছে:", v)
	case v := <-b:
		fmt.Println("Random select জিতেছে:", v)
	}
}
