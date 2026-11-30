//go:build ignore

package main

// ============================================================================
// বিষয়: Panic কী এবং কখন ব্যবহার করবেন (Panic Mechanics)
// ============================================================================
// (ক) কী এবং কেন:
// Go-তে সাধারণ ভুলের (error) জন্য `error` রিটার্ন করা হয়, exception throw করা হয় না।
// কিন্তু যদি এমন কোনো **unrecoverable** বা প্রোগ্রামারের যুক্তি-বিরোধী ঘটনা ঘটে
// (যেমন nil pointer dereference, out-of-bounds slice access, বা startup-এ
// অত্যাবশ্যক কনফিগারেশন না পাওয়া), তখন `panic` হয়।
//
// (খ) কীভাবে কাজ করে:
// `panic(msg)` কল হলে বর্তমান ফাংশনের স্বাভাবিক কাজ তৎক্ষণাৎ থেমে যায়, সেই
// ফাংশনের সব `defer` LIFO অর্ডারে চলে, এবং কল স্ট্যাক বেয়ে উপরের ফাংশনে
// উঠতে থাকে — যতক্ষণ না `recover()` দিয়ে ধরা হয় অথবা প্রোগ্রাম stack trace
// সহ ক্র্যাশ করে।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - **Rule of Thumb:** লাইব্রেরি কোডে কখনোই `panic` ব্যবহার করবেন না (সাধারণ
//   error রিটার্ন করুন)। `panic` কেবল `Must...` ধরনের startup helper-এ (যেমন
//   `regexp.MustCompile`) বা অপ্রত্যাশিত invariant ভাঙলে ব্যবহার করা উচিত।
// - এই ফাইলে আমরা `defer` দেখাবো যাতে বুঝতে পারেন panic হলেও `defer` চলে; আর
//   আসল `recover` কীভাবে করতে হয় তা পরের ফাইল `17_Recover.go`-তে থাকবে।
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/16_Panic.go
// ============================================================================

import "fmt"

func riskyOperation(shouldPanic bool) {
	defer fmt.Println("[cleanup] panic হলেও defer কিন্তু অবশ্যই চলে!")

	if shouldPanic {
		// সাধারণত `error` রিটার্ন করাই শ্রেয়; কেবল অসম্ভব অবস্থায় panic করা হয়
		panic("গুরুতর ইনভ্যারিয়েন্ট লঙ্ঘন: critical config পাওয়া যায়নি")
	}
	fmt.Println("riskyOperation নিরাপদে সম্পন্ন হয়েছে।")
}

func main() {
	fmt.Println("=== Panic মেকানিক্স (নিরাপদ ডেমো) ===")
	// ১. স্বাভাবিক চলাচল
	riskyOperation(false)

	// ২. নিচের কোডে একটি ফাংশনের ভেতর controlled panic দেখানো হলো (recover সহ যাতে
	//    `go run` এর সময় exit code 0 থাকে, কিন্তু আপনি panic ও defer-এর ক্রম দেখতে পারেন)
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("[stack unwinding ধরা পড়েছে] Panic message: %v\n", r)
			}
		}()
		riskyOperation(true)
		fmt.Println("এই লাইনটি আর কখনোই চলবে না!")
	}()

	fmt.Println("প্রোগ্রামটি নিয়ন্ত্রিতভাবে শেষ হলো।")
}
