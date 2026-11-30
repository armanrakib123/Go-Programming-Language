//go:build ignore

package main

// ============================================================================
// বিষয়: টাইপ ইনফারেন্স (Type Inference in Go)
// ============================================================================
// (ক) কী এবং কেন:
// Go একটি statically typed ভাষা হওয়া সত্ত্বেও আমাদের প্রতিবার টাইপ লিখে দিতে হয় না।
// কম্পাইলার ডানপাশের মান (literal বা expression) দেখে বামপাশের ভেরিয়েবলের টাইপ
// compile-time-এ স্বয়ংক্রিয়ভাবে নির্ধারণ করে — একেই Type Inference বলে।
//
// (খ) কীভাবে কাজ করে:
// যখন কোনো untyped literal ব্যবহার করে `:=` লেখা হয়, তখন Go ডিফল্ট টাইপ বেছে নেয়:
//   - পূর্ণসংখ্যা (`42`)        -> `int`
//   - দশমিক (`3.14`)          -> `float64`
//   - স্ট্রিং (`"hello"`)      -> `string`
//   - ক্যারেক্টার (`'ক'`)      -> `rune` (`int32`)
//   - বুলিয়ান (`true`)         -> `bool`
//   - কমপ্লেক্স (`1 + 2i`)     -> `complex128`
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - Type inference কখনোই runtime-এ হয় না (এটি Python-এর dynamic typing নয়)!
//   একবার টাইপ `int` নির্ধারিত হয়ে গেলে পরে সেই ভেরিয়েবলে `string` রাখা যাবে না।
// - যখন নির্দিষ্ট বিট সাইজ দরকার (যেমন `int32` বা `float32`), তখন explicit টাইপ
//   দিতে হবে: `var id int32 = 10` বা `id := int32(10)`।
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/07_Type_Inference.go
// ============================================================================

import "fmt"

func main() {
	a := 42        // int
	b := 3.14      // float64
	c := "Dhaka"   // string
	d := 'ক'       // rune (int32)
	e := true      // bool
	f := 2 + 3i    // complex128

	// %T ফরম্যাট স্পেসিফায়ার ভেরিয়েবলের আসল compile-time টাইপ দেখায়
	fmt.Printf("a = %-8v -> Type: %T\n", a, a)
	fmt.Printf("b = %-8v -> Type: %T\n", b, b)
	fmt.Printf("c = %-8v -> Type: %T\n", c, c)
	fmt.Printf("d = %-8c -> Type: %T\n", d, d)
	fmt.Printf("e = %-8v -> Type: %T\n", e, e)
	fmt.Printf("f = %-8v -> Type: %T\n", f, f)

	// Explicit type প্রয়োজন হলে type conversion ব্যবহার করতে হয়
	smallFloat := float32(3.14)
	bigInt := int64(1000)
	fmt.Printf("smallFloat -> %T, bigInt -> %T\n", smallFloat, bigInt)
}
