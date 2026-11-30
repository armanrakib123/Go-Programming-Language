//go:build ignore

package main

// ============================================================================
// বিষয়: Recursion ও Memoization (Top-Down DP-এর ভিত্তি)
// ============================================================================
// (ক) কী এবং কেন:
// ফাংশন নিজেকেই কল করলে তাকে Recursion বলে। প্রতিটি রিকার্সিভ ফাংশনে অবশ্যই:
//   ১. Base Case (থামার শর্ত)
//   ২. Recursive Step (সমস্যাটিকে ছোট করা) থাকতে হবে।
//
// (খ) FAANG ইন্টারভিউ টিপস:
// - Go কম্পাইলার guaranteed Tail-Call Optimization (TCO) করে না! তাই গভীর
//   রিকার্সনে (যেমন 10^6 depth) stack বড় হয় বা stack overflow হতে পারে—
//   CP-তে খুব গভীর রিকার্সনের বদলে iterative লুপ + slice stack ব্যবহার করুন।
// - Memoization দিয়ে O(2^n) ফিবোনাচ্চিকে O(n)-এ নামানো যায়।
//
// (গ) রান করার কমান্ড:
// go run 02_FUNCTIONS_AND_CLOSURES/09_Recursion.go
// ============================================================================

import "fmt"

func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)
}

func fibMemo(n int, memo map[int]int) int {
	if n <= 1 {
		return n
	}
	if val, ok := memo[n]; ok {
		return val
	}
	memo[n] = fibMemo(n-1, memo) + fibMemo(n-2, memo)
	return memo[n]
}

func main() {
	fmt.Println("5! =", factorial(5))
	memo := make(map[int]int)
	fmt.Println("Fib(40) =", fibMemo(40, memo))
}
