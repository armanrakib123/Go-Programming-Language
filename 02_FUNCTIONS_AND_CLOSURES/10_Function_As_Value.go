//go:build ignore

package main

// ============================================================================
// বিষয়: Function As Value (ফাংশন টাইপ, ম্যাপে ফাংশন ও ক্যালকুলেটর ডিসপ্যাচ)
// ============================================================================
// (ক) কী এবং কেন:
// Go-তে ফাংশন একটি ভ্যালু। একে `type` alias দিয়ে কাস্টম টাইপ বানানো যায় এবং
// slice বা map-এ সংরক্ষণ করে লম্বা `if/switch` এড়ানো যায় (Table-driven dispatch)।
//
// (গ) রান করার কমান্ড:
// go run 02_FUNCTIONS_AND_CLOSURES/10_Function_As_Value.go
// ============================================================================

import "fmt"

type MathOp func(int, int) int

func main() {
	ops := map[string]MathOp{
		"+": func(a, b int) int { return a + b },
		"-": func(a, b int) int { return a - b },
		"*": func(a, b int) int { return a * b },
	}

	for sym, fn := range ops {
		fmt.Printf("12 %s 4 = %d\n", sym, fn(12, 4))
	}
}
