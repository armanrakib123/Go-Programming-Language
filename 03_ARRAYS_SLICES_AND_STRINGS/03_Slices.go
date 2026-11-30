//go:build ignore

package main

// ============================================================================
// বিষয়: Slices (Go-এর সবচেয়ে গুরুত্বপূর্ণ ডাইনামিক ডেটা স্ট্রাকচার)
// ============================================================================
// (ক) কী এবং কেন:
// Slice হলো underlying array-এর ওপর একটি ডাইনামিক, resizeable ভিউ।
// Go কোডের ৯৯% জায়গায় Array-এর বদলে Slice (`[]T`) ব্যবহৃত হয়।
//
// (খ) FAANG ইন্টারভিউ টিপস:
// - `var s []int` হলো **nil slice** (`len=0, cap=0, s==nil`), আর `s := []int{}` বা
//   `make([]int, 0)` হলো **empty non-nil slice** (`len=0, s!=nil`)।
// - JSON encode করলে nil slice হয় `null`, আর empty slice হয় `[]`!
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/03_Slices.go
// ============================================================================

import (
	"encoding/json"
	"fmt"
)

func main() {
	var nilSlice []int
	emptySlice := []int{}
	prealloc := make([]int, 3, 10)

	b1, _ := json.Marshal(nilSlice)
	b2, _ := json.Marshal(emptySlice)
	fmt.Printf("nilSlice: len=%d cap=%d nil=%v json=%s\n", len(nilSlice), cap(nilSlice), nilSlice == nil, b1)
	fmt.Printf("emptySlice: len=%d cap=%d nil=%v json=%s\n", len(emptySlice), cap(emptySlice), emptySlice == nil, b2)
	fmt.Printf("prealloc: %v len=%d cap=%d\n", prealloc, len(prealloc), cap(prealloc))
}
