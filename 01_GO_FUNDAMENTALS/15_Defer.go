//go:build ignore

package main

// ============================================================================
// বিষয়: Defer স্টেটমেন্ট ও রিসোর্স ক্লিনআপ (Defer & LIFO Order)
// ============================================================================
// (ক) কী এবং কেন:
// ফাইল খোলা, ডাটাবেজ কানেকশন, বা `Mutex.Lock()` নেওয়ার পর কাজ শেষে সেগুলো
// বন্ধ (`Close()`, `Unlock()`) করতে ভুলে গেলে memory/resource leak বা deadlock হয়।
// `defer` নিশ্চিত করে যে ফাংশনটি যেভাবেই শেষ হোক (normal return বা panic),
// রিটার্ন করার ঠিক আগে deferred কাজটি অবশ্যই চলবে।
//
// (খ) কীভাবে কাজ করে:
// ১. **LIFO (Last-In, First-Out):** একাধিক `defer` থাকলে শেষেরটি আগে চলে (stack-এর মতো)।
// ২. **Argument Evaluation Timing:** `defer fn(x)` লিখার মুহূর্তেই `x`-এর মান
//    evaluate হয়ে সংরক্ষিত হয়, যদিও `fn` কল হয় ফাংশন রিটার্ন করার সময়!
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - লুপের ভেতরে `defer file.Close()` লিখবেন না! কারণ ফাইলটি প্রতিটি iteration-এ
//   বন্ধ না হয়ে পুরো ফাংশন শেষ হওয়া পর্যন্ত খোলা থাকবে — ফলে "too many open files"
//   ক্র্যাশ হতে পারে। লুপের কাজকে ছোট হেল্পার ফাংশনে নিয়ে সেখানে `defer` দিন।
// - `defer` যদি রিটার্ন হওয়া error চেক না করে (যেমন `file.Close()`-এর error
//   ফাইল রাইটের সময় গুরুত্বপূর্ণ), তবে wrapper ফাংশন দিয়ে error ধরুন।
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/15_Defer.go
// ============================================================================

import "fmt"

func lifoDemo() {
	fmt.Println("--- LIFO অর্ডার ডেমো ---")
	defer fmt.Println("১ম defer (সবশেষে চলবে)")
	defer fmt.Println("২য় defer")
	defer fmt.Println("৩য় defer (সবার আগে চলবে)")
	fmt.Println("ফাংশনের মূল বডি চলছে...")
}

func argEvaluationDemo() {
	fmt.Println("\n--- Argument Evaluation Timing ডেমো ---")
	x := 10
	// এখানে x-এর বর্তমান মান (10) কপি হয়ে defer-এ জমা হবে!
	defer fmt.Printf("defer চলার সময় x-এর মান: %d (কারণ আগেই evaluate হয়েছিল)\n", x)
	x = 99
	fmt.Printf("বডিতে x-এর পরিবর্তিত মান: %d\n", x)
}

func main() {
	lifoDemo()
	argEvaluationDemo()
}
