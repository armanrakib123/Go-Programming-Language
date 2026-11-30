//go:build ignore

// ============================================================================
// বিষয়: মেমোরি অ্যালোকেশন ও রিয়েল-টাইম মেমোরি পরিমাপ (Memory Allocation)
// ============================================================================
// (a) কী এবং কেন:
//     Go-তে কোড লেখার সময় আমরা শুধু লজিক দেখি, কিন্তু হিপে কতটুকু মেমোরি অ্যালোকেট হচ্ছে
//     এবং কতবার GC চলছে তা জানা প্রোডাকশন ইঞ্জিনিয়ারিংয়ের মূল দক্ষতা।
//     এই ফাইলে `runtime.MemStats` ব্যবহার করে সরাসরি অ্যালোকেশন পরিমাপ করা হয়েছে।
//
// (b) কী কী দেখব:
//     - Zero-value বনাম Pre-allocated slice (`make([]T, 0, cap)`) এর মেমোরি পার্থক্য
//     - Struct Field Alignment (মেমোরি প্যাডিং কমানোর কৌশল!)
//     - `runtime.ReadMemStats` দিয়ে `TotalAlloc` এবং `Mallocs` মাপা
//
// (c) FAANG ইন্টারভিউ টিপস (Struct Padding / Memory Alignment):
//     64-bit CPU-তে ভ্যারিয়েবলগুলো 8-byte boundary-তে align হয়।
//     তাই struct ফিল্ডগুলোকে বড় থেকে ছোট সাইজে (যেমন int64 -> int32 -> bool) সাজালে
//     struct-এর মোট মেমোরি সাইজ ২৫-৫০% পর্যন্ত কমানো যায়!
//
// রান করার কমান্ড: go run 05_POINTERS_AND_MEMORY/11_Memory_Allocation.go
// ============================================================================

package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

// BadLayout ভুল অর্ডারে ফিল্ড সাজানো (Padding বেশি নষ্ট হয়)
// [bool (1B) + 7B padding] + [int64 (8B)] + [bool (1B) + 7B padding] = 24 bytes!
type BadLayout struct {
	Active bool
	ID     int64
	Admin  bool
}

// GoodLayout সঠিক অর্ডারে সাজানো (বড় থেকে ছোট)
// [int64 (8B)] + [bool (1B) + bool (1B) + 6B padding] = 16 bytes! (৩৩% সাশ্রয়!)
type GoodLayout struct {
	ID     int64
	Active bool
	Admin  bool
}

func measureAllocations(name string, fn func()) {
	runtime.GC() // পরিষ্কার বেসলাইনের জন্য
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)

	fn()

	runtime.ReadMemStats(&after)
	fmt.Printf("[%s] TotalAlloc: %d bytes | Mallocs: %d | HeapObjects delta: %d\n",
		name,
		after.TotalAlloc-before.TotalAlloc,
		after.Mallocs-before.Mallocs,
		int64(after.HeapObjects)-int64(before.HeapObjects),
	)
}

func main() {
	fmt.Println("=== Struct Memory Alignment ===")
	fmt.Printf("BadLayout size : %d bytes\n", unsafe.Sizeof(BadLayout{}))
	fmt.Printf("GoodLayout size: %d bytes\n\n", unsafe.Sizeof(GoodLayout{}))

	const n = 10000

	fmt.Println("=== Slice Pre-allocation বনাম Dynamic Growth ===")
	// ১. Pre-allocation ছাড়া append: বারবার array বড় করতে গিয়ে অনেক অ্যালোকেশন হয়
	measureAllocations("Dynamic Append", func() {
		var s []int
		for i := 0; i < n; i++ {
			s = append(s, i)
		}
		_ = s
	})

	// ২. Pre-allocated capacity সহ append: মাত্র ১টি অ্যালোকেশন!
	measureAllocations("Pre-allocated make", func() {
		s := make([]int, 0, n)
		for i := 0; i < n; i++ {
			s = append(s, i)
		}
		_ = s
	})
}
