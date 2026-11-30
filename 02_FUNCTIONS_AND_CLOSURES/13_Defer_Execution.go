//go:build ignore

package main

// ============================================================================
// বিষয়: Defer Execution Order (LIFO স্ট্যাক ও Argument Evaluation Time)
// ============================================================================
// (ক) কী এবং কেন:
// `defer` স্টেটমেন্টের দুটি সূক্ষ্ম নিয়ম যা প্রায় প্রতিটি Go ইন্টারভিউতে আসে:
//   ১. একাধিক `defer` **LIFO** (Last-In, First-Out) ক্রমে চলে।
//   ২. `defer`-এর আর্গুমেন্টগুলো `defer` লাইনটি এক্সিকিউট হওয়ার **সাথে সাথেই**
//      মূল্যায়িত (evaluated) হয়, ফাংশন শেষে নয়!
//
// (গ) রান করার কমান্ড:
// go run 02_FUNCTIONS_AND_CLOSURES/13_Defer_Execution.go
// ============================================================================

import "fmt"

func argumentEvalDemo() {
	x := 10
	defer fmt.Println("defer-এ ক্যাপচারড x (সাথে সাথে মূল্যায়িত):", x) // ১০ প্রিন্ট হবে!
	defer func() {
		fmt.Println("closure-এ বর্তমান x (শেষে মূল্যায়িত):", x) // ২০ প্রিন্ট হবে!
	}()
	x = 20
	fmt.Println("ফাংশনের ভেতর x:", x)
}

func lifoOrderDemo() {
	for i := 1; i <= 3; i++ {
		defer fmt.Println("LIFO defer:", i) // আউটপুট: 3, 2, 1
	}
}

func main() {
	argumentEvalDemo()
	fmt.Println("---")
	lifoOrderDemo()
}
