//go:build ignore

package main

// ============================================================================
// বিষয়: Closures (Lexical Scope থেকে ভ্যারিয়েবল ক্যাপচার)
// ============================================================================
// (ক) কী এবং কেন:
// যখন একটি ফাংশন তার বাইরের (enclosing) স্কোপের ভ্যারিয়েবলকে রেফারেন্স করে এবং
// বাইরের ফাংশন রিটার্ন করার পরও ওই state ধরে রাখে, তাকে **Closure** বলে।
//
// (খ) FAANG ইন্টারভিউ টিপস:
// - Go 1.22+ এ `for` লুপের প্রতিটি ইটারেশনের ভ্যারিয়েবল আলাদা instance হয়, ফলে
//   পুরোনো loop-variable capture বাগটি দূর হয়েছে। তবু Go 1.21 বা তার নিচে
//   লুপ ভ্যারিয়েবল shadow (`i := i`) বা প্যারামিটার হিসেবে পাস করতে হতো!
// - ক্যাপচার করা ভ্যারিয়েবলগুলো সাধারণত Heap-এ escape করে।
//
// (গ) রান করার কমান্ড:
// go run 02_FUNCTIONS_AND_CLOSURES/08_Closures.go
// ============================================================================

import "fmt"

func makeCounter(start int) func() int {
	count := start
	return func() int {
		count++
		return count
	}
}

func makeRateLimiter(limit int) func() bool {
	used := 0
	return func() bool {
		if used >= limit {
			return false
		}
		used++
		return true
	}
}

func main() {
	c1 := makeCounter(0)
	c2 := makeCounter(100)
	fmt.Println("c1:", c1(), c1(), c1()) // 1 2 3
	fmt.Println("c2:", c2(), c2())       // 101 102 (স্বাধীন state)

	allow := makeRateLimiter(2)
	fmt.Println("req1:", allow(), "req2:", allow(), "req3:", allow())
}
