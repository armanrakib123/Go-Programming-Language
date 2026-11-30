//go:build ignore

package main

// ============================================================================
// বিষয়: Slice Expressions (`s[low:high]` এবং `s[low:high:max]`)
// ============================================================================
// (ক) কী এবং কেন:
// `s[low:high]` এ `low` অন্তর্ভুক্ত (inclusive), `high` বর্জিত (exclusive)।
// ৩-ইনডেক্স এক্সপ্রেশন `s[low:high:max]`-এ নতুন `cap = max - low` নির্ধারিত হয়।
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/08_Slice_Expressions.go
// ============================================================================

import "fmt"

func main() {
	nums := []int{0, 1, 2, 3, 4, 5}
	fmt.Println("nums[1:4]:", nums[1:4]) // [1 2 3]
	fmt.Println("nums[:3]: ", nums[:3])  // [0 1 2]
	fmt.Println("nums[3:]: ", nums[3:])  // [3 4 5]

	bounded := nums[1:3:4]
	fmt.Printf("nums[1:3:4] -> val=%v, len=%d, cap=%d\n", bounded, len(bounded), cap(bounded))
}
