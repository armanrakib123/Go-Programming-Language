//go:build ignore

package main

// ============================================================================
// বিষয়: `comparable` Constraint (Generic Set ও Map Key-তে অপরিহার্য)
// ============================================================================
// (ক) কী এবং কেন:
// যেসব টাইপে `==` এবং `!=` সাপোর্টেড, কেবল তারাই `comparable` কনস্ট্রেইন্ট পূরণ করে।
// Generic Set বা Deduplicate ফাংশন লিখতে `comparable` বাধ্যতামূলক।
//
// (গ) রান করার কমান্ড:
// go run 08_GENERICS_AND_ADVANCED_TYPES/05_Comparable_Constraint.go
// ============================================================================

import "fmt"

func Unique[T comparable](items []T) []T {
	seen := make(map[T]struct{}, len(items))
	res := make([]T, 0, len(items))
	for _, item := range items {
		if _, ok := seen[item]; !ok {
			seen[item] = struct{}{}
			res = append(res, item)
		}
	}
	return res
}

func main() {
	fmt.Println(Unique([]int{1, 2, 2, 3, 1, 4}))
	fmt.Println(Unique([]string{"go", "rust", "go"}))
}
