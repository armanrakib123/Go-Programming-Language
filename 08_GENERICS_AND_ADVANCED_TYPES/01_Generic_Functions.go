//go:build ignore

package main

// ============================================================================
// বিষয়: Generic Functions (Go 1.18+ Type Parameters দিয়ে কোড ডুপ্লিকেশন কমানো)
// ============================================================================
// (ক) কী এবং কেন:
// আগে `int`, `float64`, `string`-এর জন্য আলাদা `MinInt`, `MinString` লিখতে হতো।
// Generics (`[T cmp.Ordered]`) দিয়ে একবার লিখলেই সব টাইপে compile-time type safety
// সহ কাজ করে! (Rust-এর `fn min<T: Ord>(a: T, b: T) -> T`-এর মতো!)
//
// (গ) রান করার কমান্ড:
// go run 08_GENERICS_AND_ADVANCED_TYPES/01_Generic_Functions.go
// ============================================================================

import (
	"cmp"
	"fmt"
)

func Min[T cmp.Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func Contains[T comparable](slice []T, target T) bool {
	for _, v := range slice {
		if v == target {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println("Min int:", Min(10, 4))
	fmt.Println("Min string:", Min("apple", "banana"))
	fmt.Println("Contains:", Contains([]string{"go", "rust"}, "go"))
}
