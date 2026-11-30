//go:build ignore

// ============================================================================
// বিষয়: Channels — Goroutine-গুলোর মধ্যে নিরাপদ যোগাযোগের মাধ্যম
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/04_Channels.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - `channel` হলো একটি typed conduit (পাইপ) যার মাধ্যমে একটি `goroutine` আরেকটি
//      `goroutine`-এ নিরাপদে ডেটা পাঠাতে (`ch <- val`) ও গ্রহণ করতে (`val := <-ch`) পারে।
//    - এটি ভেতরে ভেতরে একটি lock-protected queue (`hchan` struct) ব্যবহার করে,
//      ফলে আলাদা `sync.Mutex` ছাড়াই race-free যোগাযোগ করা যায়।
//
// ২. কীভাবে কাজ করে:
//    - `make(chan T)` দিয়ে zero-capacity (unbuffered) channel তৈরি হয়।
//    - একটি nil channel-এ send বা receive করলে চিরতরে block হয় (deadlock)।
//    - `len(ch)` ও `cap(ch)` দিয়ে channel-এ থাকা element ও capacity দেখা যায়।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - Channel Axiom-গুলো মনে রাখুন:
//      1) `nil` channel-এ send/receive = চিরতরে block।
//      2) `closed` channel-এ send = **panic**!
//      3) `closed` channel থেকে receive = সাথে সাথে zero-value রিটার্ন (এবং `ok == false`)।
//      4) `closed` বা `nil` channel `close()` করলে = **panic**!

package main

import (
	"fmt"
)

type JobResult struct {
	WorkerID int
	Value    int
}

func main() {
	fmt.Println("=== Channels মৌলিক ডেমো ===")

	// ১. String channel তৈরি ও ডেটা আদান-প্রদান
	messages := make(chan string)

	go func() {
		// মেইন goroutine-এর সাথে handshake করে ডেটা পাঠাবে
		messages <- "Go Channel থেকে সালাম!"
	}()

	received := <-messages
	fmt.Println("প্রাপ্ত মেসেজ:", received)

	// ২. Struct type-এর channel ব্যবহার করে একাধিক worker থেকে রেজাল্ট সংগ্রহ
	results := make(chan JobResult, 3)

	for id := 1; id <= 3; id++ {
		go func(workerID int) {
			results <- JobResult{
				WorkerID: workerID,
				Value:    workerID * 100,
			}
		}(id)
	}

	fmt.Println("Worker-দের ফলাফল:")
	for range 3 {
		res := <-results
		fmt.Printf("  Worker #%d -> মান: %d\n", res.WorkerID, res.Value)
	}

	// ৩. Zero value এবং nil channel সম্পর্কে সতর্কতা
	var nilChan chan int
	fmt.Printf("nil channel? %v (len=%d, cap=%d)\n", nilChan == nil, len(nilChan), cap(nilChan))
}
