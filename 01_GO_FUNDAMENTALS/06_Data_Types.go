//go:build ignore

package main

// ============================================================================
// বিষয়: Go-এর মৌলিক ডেটা টাইপসমূহ (Basic Data Types & Memory Sizes)
// ============================================================================
// (ক) কী এবং কেন:
// Go একটি statically typed ভাষা। সঠিক ডেটা টাইপ নির্বাচন করলে মেমরি ব্যবহার কমে
// এবং integer overflow-এর মতো বাগ এড়ানো যায়। Go-তে মূলত ৪ ধরনের basic type আছে:
//   ১. Boolean (`bool`)
//   ২. Numeric (`int`, `int8..64`, `uint..64`, `float32/64`, `complex64/128`)
//   ৩. Byte ও Rune (`byte` হলো `uint8`-এর alias, `rune` হলো `int32`-এর alias)
//   ৪. String (`string` — immutable UTF-8 byte sequence)
//
// (খ) কীভাবে কাজ করে:
// `int` এবং `uint`-এর আকার CPU আর্কিটেকচারের ওপর নির্ভর করে (64-bit সিস্টেমে
// 8 bytes, 32-bit সিস্টেমে 4 bytes)। `unsafe.Sizeof` দিয়ে প্রতিটি টাইপের প্রকৃত
// মেমরি সাইজ বাইটে মাপা যায়।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - **কখন `int64` বনাম `int`?** সাধারণ লুপ/ইনডেক্সে `int` ব্যবহার করুন (idiomatic)।
//   কিন্তু ডাটাবেস ID, byte offset, বা file size/timestamp (Unix nanos)-এ সবসময়
//   explicit `int64` ব্যবহার করুন যাতে 32-bit সিস্টেমে overflow না হয়!
// - **Currency/Money:** কখনোই `float64` দিয়ে টাকা-পয়সা হিসাব করবেন না (floating
//   point precision error হয়, যেমন `0.1 + 0.2 != 0.3`); `int64` দিয়ে পয়সা/cents রাখুন!
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/06_Data_Types.go
// ============================================================================

import (
	"fmt"
	"math"
	"unsafe"
)

func main() {
	var flag bool = true
	var age int = 28
	var small int8 = 127
	var big uint64 = math.MaxUint64
	var price float64 = 99.95
	var c complex128 = complex(3, 4) // 3 + 4i

	// byte = uint8 (ASCII বা raw binary data), rune = int32 (Unicode code point)
	var rawByte byte = 'A'
	var banglaRune rune = 'অ'
	var text string = "Go বাংলা"

	fmt.Println("=== Go Basic Data Types ও Memory Size ===")
	fmt.Printf("bool       : %-10v (size: %d bytes)\n", flag, unsafe.Sizeof(flag))
	fmt.Printf("int        : %-10d (size: %d bytes)\n", age, unsafe.Sizeof(age))
	fmt.Printf("int8       : %-10d (size: %d bytes)\n", small, unsafe.Sizeof(small))
	fmt.Printf("uint64     : %-20d (size: %d bytes)\n", big, unsafe.Sizeof(big))
	fmt.Printf("float64    : %-10.2f (size: %d bytes)\n", price, unsafe.Sizeof(price))
	fmt.Printf("complex128 : %-10v (size: %d bytes)\n", c, unsafe.Sizeof(c))
	fmt.Printf("byte ('A') : %-10d (size: %d bytes)\n", rawByte, unsafe.Sizeof(rawByte))
	fmt.Printf("rune ('অ') : %-10U (size: %d bytes)\n", banglaRune, unsafe.Sizeof(banglaRune))
	fmt.Printf("string     : %-10q (header size: %d bytes)\n", text, unsafe.Sizeof(text))

	// Floating point precision সতর্কতা
	fmt.Printf("\nসতর্কতা (IEEE 754): 0.1 + 0.2 = %.17f (সমান 0.3? %v)\n", 0.1+0.2, (0.1+0.2) == 0.3)
}
