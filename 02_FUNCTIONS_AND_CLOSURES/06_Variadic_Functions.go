//go:build ignore

package main

// ============================================================================
// বিষয়: Variadic Functions (`...T` দিয়ে অনির্দিষ্ট সংখ্যক আর্গুমেন্ট)
// ============================================================================
// (ক) কী এবং কেন:
// যে ফাংশন ০, ১, বা যেকোনো সংখ্যক আর্গুমেন্ট নিতে পারে (যেমন `fmt.Println`, `append`)
// তাকে Variadic Function বলে। ফাংশনের ভেতরে `nums ...int` আসলে একটি `[]int` স্লাইস।
//
// (খ) FAANG ইন্টারভিউ টিপস:
// - Variadic parameter সবসময় ফাংশনের সর্বশেষ প্যারামিটার হতে হবে।
// - আগে থেকে থাকা স্লাইস পাস করতে `sum(slice...)` এভাবে unpack (`...`) করতে হয়।
//
// (গ) রান করার কমান্ড:
// go run 02_FUNCTIONS_AND_CLOSURES/06_Variadic_Functions.go
// ============================================================================

import "fmt"

func sumAll(label string, nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	fmt.Printf("%s -> আইটেম সংখ্যা=%d, যোগফল=%d\n", label, len(nums), total)
	return total
}

func main() {
	sumAll("খালি")
	sumAll("তিনটি সংখ্যা", 10, 20, 30)

	existing := []int{5, 10, 15, 20}
	sumAll("স্লাইস আনপ্যাক", existing...)
}
