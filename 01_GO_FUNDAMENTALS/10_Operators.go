//go:build ignore

package main

// ============================================================================
// বিষয়: অপারেটরসমূহ (Arithmetic, Logical, Bitwise & Precedence)
// ============================================================================
// (ক) কী এবং কেন:
// Go-তে গাণিতিক, তুলনামূলক, লজিক্যাল এবং বিটওয়াইজ অপারেটর রয়েছে। তবে C/Java-র
// চেয়ে Go-তে অপারেটর সংখ্যা ও precedence অনেক সরল (মাত্র ৫টি precedence লেভেল)।
//
// (খ) কীভাবে কাজ করে:
// গুরুত্বপূর্ণ Go-নির্দিষ্ট নিয়ম:
//   - `++` এবং `--` কেবল **statement**, expression নয়! অর্থাৎ `j := i++` অবৈধ।
//   - Go-তে pre-increment (`++i`) নেই, কেবল post-increment (`i++`) আছে।
//   - Bitwise NOT করতে `~` নয়, `^` ব্যবহার করা হয় (`^x`)।
//   - Bit-clear অপারেটর আছে: `&^` (`a &^ b` মানে `a`-র সেই বিটগুলো 0 করো যেগুলো `b`-তে 1)।
//
// (গ) FAANG ইন্টারভিউ টিপস (Bit Manipulation):
// - CP ও সিস্টেম ইন্টারভিউতে `&^` (AND NOT) খুব কাজে আসে flag বন্ধ করতে।
// - Odd/Even চেক: `(n & 1) == 1`
// - Power of 2 চেক: `n > 0 && (n&(n-1)) == 0`
// - একটি number-কে XOR করে দুটো identical সংখ্যা বাদ দেওয়া: `a ^ a == 0`
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/10_Operators.go
// ============================================================================

import "fmt"

func main() {
	x, y := 15, 4

	// ১. Arithmetic Operators
	fmt.Printf("যোগ: %d, বিয়োগ: %d, গুণ: %d, ভাগ (int): %d, ভাগশেষ: %d\n",
		x+y, x-y, x*y, x/y, x%y)

	// ২. Increment / Decrement (statement হিসেবে)
	counter := 10
	counter++ // বৈধ; কিন্তু `val := counter++` অবৈধ!
	fmt.Printf("counter++ এর পর: %d\n", counter)

	// ৩. Logical Operators (Short-circuit evaluation অনুসরণ করে)
	isValid := true
	if isValid || expensiveCheck() {
		fmt.Println("Short-circuit: প্রথম শর্ত true হওয়ায় expensiveCheck() কল হয়নি!")
	}

	// ৪. Bitwise Operators
	a, b := uint8(0b1100), uint8(0b1010)
	fmt.Printf("a     = %04b (%d)\n", a, a)
	fmt.Printf("b     = %04b (%d)\n", b, b)
	fmt.Printf("a & b = %04b (AND)\n", a&b)
	fmt.Printf("a | b = %04b (OR)\n", a|b)
	fmt.Printf("a ^ b = %04b (XOR)\n", a^b)
	fmt.Printf("a &^ b= %04b (Bit Clear: b-এর 1 বিটগুলো a থেকে মুছে দেয়)\n", a&^b)

	// ৫. Power of 2 চেক (ইন্টারভিউ ক্লাসিক)
	for _, n := range []int{0, 1, 8, 12, 16} {
		isPow2 := n > 0 && (n&(n-1)) == 0
		fmt.Printf("%d কি 2-এর ঘাত? %v\n", n, isPow2)
	}
}

func expensiveCheck() bool {
	fmt.Println("expensiveCheck কল হয়েছে!")
	return true
}
