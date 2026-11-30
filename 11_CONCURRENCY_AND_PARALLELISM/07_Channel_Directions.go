//go:build ignore

// ============================================================================
// বিষয়: Channel Directions — Type-Safe Send-Only ও Receive-Only Channels
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/07_Channel_Directions.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - ফাংশনের signature-এ বলে দেওয়া যায় সে channel-এ শুধু ডেটা পাঠাবে (`chan<- T`)
//      নাকি শুধু ডেটা পড়বে (`<-chan T`)।
//    - এর ফলে compile-time-এ ভুল ব্যবহার ধরা পড়ে! যেমন: যে consumer ফাংশনের
//      কাজ শুধু ডেটা পড়া, সে ভুল করে `close(ch)` করলে compiler error দেবে।
//
// ২. কীভাবে কাজ করে:
//    - `chan<- T`: Send-only channel (তীর চিহ্ন channel-এর দিকে যাচ্ছে)।
//    - `<-chan T`: Receive-only channel (তীর চিহ্ন channel থেকে বের হচ্ছে)।
//    - একটি bidirectional `chan T` স্বয়ংক্রিয়ভাবে `chan<- T` বা `<-chan T`-তে
//      convert হয়, কিন্তু উল্টোটা (narrow থেকে wide) সম্ভব নয়।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - Go idiom: "যে goroutine channel-এ ডেটা লেখে (owner/producer), কেবল সেই
//      channel-টি `close()` করবে।" তাই producer রিটার্ন করে `<-chan T`!

package main

import "fmt"

// producer রিটার্ন করে একটি receive-only channel (`<-chan int`),
// যাতে caller এটিতে ডেটা লিখতে বা ভুল করে close করতে না পারে।
func producer(count int) <-chan int {
	out := make(chan int, count)
	go func() {
		defer close(out) // Owner goroutine-ই কেবল channel close করবে
		for i := 1; i <= count; i++ {
			out <- i * 10
		}
	}()
	return out
}

// transformer একটি receive-only channel থেকে পড়ে এবং send-only channel-এ লেখে।
func transformer(in <-chan int, out chan<- int) {
	defer close(out)
	for v := range in {
		out <- v + 5
	}
}

// consumer শুধুই receive-only channel গ্রহণ করে।
func consumer(in <-chan int) {
	for v := range in {
		fmt.Printf("  [Consumer] প্রসেস করা মান: %d\n", v)
	}
}

func main() {
	fmt.Println("=== Channel Directions ডেমো ===")
	raw := producer(5)
	processed := make(chan int)

	go transformer(raw, processed)
	consumer(processed)
	fmt.Println("সব ডেটা Type-Safe pipeline দিয়ে প্রসেস হয়েছে।")
}
