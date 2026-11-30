//go:build ignore

package main

// ============================================================================
// বিষয়: লুপ সিস্টেম (`for` — Go-এর একমাত্র লুপ কীওয়ার্ড)
// ============================================================================
// (ক) কী এবং কেন:
// Go ভাষায় `while` বা `do-while` কীওয়ার্ড নেই — কেবল একটিই লুপ কীওয়ার্ড: `for`!
// এক কীওয়ার্ড দিয়েই C-style 3-part লুপ, while-style লুপ, infinite লুপ,
// এমনকি range-based iteration সবকিছু করা যায়।
//
// (খ) কীভাবে কাজ করে:
// ১. Classic 3-component: `for i := 0; i < n; i++`
// ২. While-style: `for condition`
// ৩. Infinite loop: `for { ... }` (সার্ভার লিসেনার বা worker loop-এ ব্যবহৃত হয়)
// ৪. `for range`: slice, map, string, channel এবং Go 1.22+ এ **integer range** (`for i := range 5`)!
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - **Go 1.22+ Integer Range:** এখন `for i := range 5 { ... }` সরাসরি লেখা যায় (0 থেকে 4)!
// - **Value copy সতর্কতা (`for _, v := range slice`):** প্রতিটি ইটারেশনে `v` হলো
//   এলিমেন্টের একটি **কপি**! বড় struct-এর ওপর লুপ চালালে বা এলিমেন্ট modify
//   করতে চাইলে index (`slice[i]`) ব্যবহার করুন।
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/13_For_Loops.go
// ============================================================================

import "fmt"

func main() {
	// ১. Classic C-style for loop
	fmt.Print("Classic loop: ")
	for i := 0; i < 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// ২. Go 1.22+ Integer Range (খুবই পরিষ্কার!)
	fmt.Print("Range over int (Go 1.22+): ")
	for i := range 5 {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// ৩. While-style loop
	power := 1
	fmt.Print("Powers of 2 (< 50): ")
	for power < 50 {
		fmt.Printf("%d ", power)
		power *= 2
	}
	fmt.Println()

	// ৪. Slice-এর ওপর `for range`
	langs := []string{"Go", "Rust", "C++"}
	for idx, lang := range langs {
		fmt.Printf("  index=%d, value=%s\n", idx, lang)
	}

	// ৫. Infinite loop with break
	attempts := 0
	for {
		attempts++
		if attempts == 3 {
			fmt.Printf("Retry #%d সফল হয়েছে, লুপ থামানো হলো।\n", attempts)
			break
		}
	}
}
