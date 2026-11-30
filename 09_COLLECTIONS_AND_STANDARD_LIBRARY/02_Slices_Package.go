//go:build ignore

package main

// ============================================================================
// বিষয়: `slices` প্যাকেজ (Go 1.21+ Generic, Fast & Zero-Alloc Helpers)
// ============================================================================
// (খ) FAANG ইন্টারভিউ টিপস:
// আধুনিক Go-তে `sort.Slice` (যা reflection ব্যবহার করে)-এর চেয়ে **`slices.Sort`**
// এবং **`slices.SortFunc`** অনেক দ্রুত ও type-safe!
//
// (গ) রান করার কমান্ড:
// go run 09_COLLECTIONS_AND_STANDARD_LIBRARY/02_Slices_Package.go
// ============================================================================

import (
	"cmp"
	"fmt"
	"slices"
)

func main() {
	nums := []int{5, 1, 4, 2, 2, 3}
	slices.Sort(nums)
	nums = slices.Compact(nums) // পাশের ডুপ্লিকেট বাদ দেয় (sorted স্লাইসে unique!)
	fmt.Println("Sorted + Compact:", nums)

	idx, found := slices.BinarySearch(nums, 4)
	fmt.Printf("BinarySearch(4): idx=%d, found=%v\n", idx, found)

	words := []string{"bb", "aaa", "c"}
	slices.SortFunc(words, func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	})
	fmt.Println("Sorted by length:", words)
}
