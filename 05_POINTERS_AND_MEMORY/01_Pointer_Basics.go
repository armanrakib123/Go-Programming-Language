//go:build ignore

// ============================================================================
// বিষয়: পয়েন্টার বেসিক্স (Pointer Basics)
// ============================================================================
// (a) কী এবং কেন:
//     পয়েন্টার হলো এমন একটি ভ্যারিয়েবল যা কোনো মান (value) সরাসরি সংরক্ষণ না করে,
//     অন্য একটি ভ্যারিয়েবলের মেমোরি ঠিকানা (memory address) ধারণ করে।
//     Go-তে বড় struct বা data কপি না করে ফাংশনে পাঠাতে এবং original ডেটা
//     পরিবর্তন (mutate) করতে পয়েন্টার ব্যবহার করা হয়।
//
// (b) Rust/Systems প্যারালাল:
//     Go-তে `&x` মানে Rust-এর mutable borrow (`&mut x`) বা immutable borrow (`&x`)-এর মতো
//     ঠিকানা নেওয়া; তবে Go-তে আলাদা borrow checker নেই — Garbage Collector (GC)
//     মেমোরির লাইফটাইম ম্যানেজ করে। Go-তে C/C++-এর মতো pointer arithmetic (`ptr++`) নিষিদ্ধ
//     (যদি না `unsafe` ব্যবহার করা হয়), যা Go-কে memory-safe রাখে।
//
// (c) FAANG/Google ইন্টারভিউ টিপস:
//     - Go সবসময় "Pass by Value"! এমনকি যখন আপনি `*T` পাঠান, তখনও পয়েন্টারের ঠিকানাটি
//       value হিসেবে কপি হয়ে যায়।
//     - `var p *int` এর zero value হলো `nil`।
//
// রান করার কমান্ড: go run 05_POINTERS_AND_MEMORY/01_Pointer_Basics.go
// ============================================================================

package main

import "fmt"

func main() {
	// ধাপ ১: একটি সাধারণ int ভ্যারিয়েবল ডিক্লেয়ার করা হলো।
	// মেমোরিতে `score` এর জন্য 8 bytes (64-bit OS-এ) জায়গা বরাদ্দ হয়।
	score := 95

	// ধাপ ২: `&` (Address-of operator) দিয়ে `score`-এর মেমোরি ঠিকানা নেওয়া হলো।
	// `ptr`-এর টাইপ হলো `*int` (অর্থাৎ "pointer to an int")।
	var ptr *int = &score

	fmt.Println("=== পয়েন্টার বেসিক্স ===")
	fmt.Printf("score-এর মান (value): %d\n", score)
	fmt.Printf("score-এর মেমোরি ঠিকানা (&score): %p\n", &score)
	fmt.Printf("ptr-এর ভেতরে থাকা ঠিকানা (ptr): %p\n", ptr)
	fmt.Printf("ptr-এর নিজের মেমোরি ঠিকানা (&ptr): %p\n", &ptr)

	// ধাপ ৩: `*ptr` (Dereference) দিয়ে মূল ভ্যারিয়েবলের মান পড়া ও পরিবর্তন করা।
	fmt.Printf("ptr যাকে নির্দেশ করছে তার মান (*ptr): %d\n", *ptr)

	*ptr = 100 // মেমোরি ঠিকানায় গিয়ে সরাসরি মান পরিবর্তন করা হলো
	fmt.Printf("পরিবর্তনের পর score-এর নতুন মান: %d\n", score)

	// ধাপ ৪: পয়েন্টারের পয়েন্টার (Pointer to Pointer: `**int`)
	// মাঝে মাঝে C-style API বা ডাবল ইন্ডিরেকশনের কনসেপ্ট বোঝার জন্য এটি কাজে লাগে।
	ptrToPtr := &ptr
	fmt.Printf("ptrToPtr (%T) -> *ptrToPtr (%p) -> **ptrToPtr (%d)\n",
		ptrToPtr, *ptrToPtr, **ptrToPtr)
}
