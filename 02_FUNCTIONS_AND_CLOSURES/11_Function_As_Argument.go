//go:build ignore

package main

// ============================================================================
// বিষয়: Function As Argument (Higher-Order Functions: Filter / Map / Reduce)
// ============================================================================
// (ক) কী এবং কেন:
// একটি ফাংশন যখন অন্য ফাংশনকে প্যারামিটার হিসেবে নেয় (যেমন `sort.Slice`,
// HTTP middleware, অথবা `filter`), তখন কোড অত্যন্ত নমনীয় ও পুনর্ব্যবহারযোগ্য হয়।
//
// (গ) রান করার কমান্ড:
// go run 02_FUNCTIONS_AND_CLOSURES/11_Function_As_Argument.go
// ============================================================================

import "fmt"

func filterInts(nums []int, predicate func(int) bool) []int {
	var res []int
	for _, n := range nums {
		if predicate(n) {
			res = append(res, n)
		}
	}
	return res
}

func mapInts(nums []int, transform func(int) int) []int {
	res := make([]int, len(nums))
	for i, n := range nums {
		res[i] = transform(n)
	}
	return res
}

func main() {
	data := []int{1, 2, 3, 4, 5, 6}
	evens := filterInts(data, func(n int) bool { return n%2 == 0 })
	doubled := mapInts(evens, func(n int) int { return n * 2 })
	fmt.Println("মূল:", data)
	fmt.Println("জোড়:", evens)
	fmt.Println("দ্বিগুণ:", doubled)
}
