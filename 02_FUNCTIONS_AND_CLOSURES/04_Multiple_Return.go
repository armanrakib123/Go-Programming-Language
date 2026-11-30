//go:build ignore

package main

// ============================================================================
// বিষয়: Multiple Return Values (Go-এর অন্যতম সিগনেচার ফিচার)
// ============================================================================
// (ক) কী এবং কেন:
// Exception (`try/catch`) না থাকায় Go-তে ফাংশন একসাথে `(result, error)` অথবা
// `(value, ok)` রিটার্ন করে। এতে কল-সাইটেই error হ্যান্ডলিং বাধ্যতামূলক ও স্পষ্ট হয়।
//
// (গ) রান করার কমান্ড:
// go run 02_FUNCTIONS_AND_CLOSURES/04_Multiple_Return.go
// ============================================================================

import (
	"errors"
	"fmt"
)

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("শূন্য দিয়ে ভাগ করা যায় না")
	}
	return a / b, nil
}

func minMax(nums []int) (int, int, bool) {
	if len(nums) == 0 {
		return 0, 0, false
	}
	mn, mx := nums[0], nums[0]
	for _, v := range nums[1:] {
		if v < mn {
			mn = v
		}
		if v > mx {
			mx = v
		}
	}
	return mn, mx, true
}

func main() {
	if res, err := divide(10, 2); err == nil {
		fmt.Println("ভাগফল:", res)
	}
	if _, err := divide(10, 0); err != nil {
		fmt.Println("ত্রুটি:", err)
	}

	mn, mx, ok := minMax([]int{7, 2, 19, 4})
	fmt.Printf("min=%d, max=%d, ok=%v\n", mn, mx, ok)
}
