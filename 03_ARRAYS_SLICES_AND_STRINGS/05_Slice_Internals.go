//go:build ignore

package main

// ============================================================================
// বিষয়: Slice Internals (24-byte Slice Header: Data Pointer, Len, Cap)
// ============================================================================
// (ক) কী এবং কেন:
// প্রতিটি slice আসলে ২৪ বাইটের (64-bit OS) একটি header struct:
//   `type SliceHeader struct { Data uintptr; Len int; Cap int }`
//   (Rust-এ এটি `Vec<T>` / slice `&[T]`-এর মতো!)
//
// (খ) FAANG ইন্টারভিউ টিপস (Aliasing Bug!):
// দুটি স্লাইস একই underlying array শেয়ার করলে একটার ভেতর append করলে অন্যটার
// অদেখা অংশ overwrite হয়ে যেতে পারে! সমাধান: Full slice expression `s[a:b:b]`!
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/05_Slice_Internals.go
// ============================================================================

import (
	"fmt"
	"unsafe"
)

func main() {
	base := []int{10, 20, 30, 40, 50}
	fmt.Println("Slice header size (bytes):", unsafe.Sizeof(base))

	// ১. Aliasing ফাঁদ: sub-এর cap=4 থাকায় append করলে base[3] বদলে যাবে!
	sub := base[1:3] // [20, 30], len=2, cap=4
	sub = append(sub, 999)
	fmt.Println("Aliasing-এর পর base:", base) // base[3] হয়ে গেছে 999!

	// ২. নিরাপদ উপায়: full slice expression s[low:high:max] দিয়ে cap সীমিত করা
	safe := base[1:3:3] // len=2, cap=2 -> append করলে নতুন অ্যারে তৈরি হবে
	safe = append(safe, 777)
	fmt.Println("safe:", safe, "| base অপরিবর্তিত:", base)
}
