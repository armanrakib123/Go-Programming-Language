//go:build ignore

package main

// ============================================================================
// বিষয়: টাইপ কনভার্শন (Explicit Type Conversion — No Implicit Casting)
// ============================================================================
// (ক) কী এবং কেন:
// C/JavaScript-এর মতো Go-তে কখনোই *স্বয়ংক্রিয়* (implicit) টাইপ রূপান্তর হয় না।
// এমনকি `int` এবং `int64` একসাথে যোগ করা যায় না! এর উদ্দেশ্য হলো data loss বা
// silent overflow বাগ শুরুতেই compile-time-এ আটকে দেওয়া।
//
// (খ) কীভাবে কাজ করে:
// সিনট্যাক্স: `TargetType(value)` — যেমন `float64(x)`, `int(y)`, `string(bytes)`।
// তবে মনে রাখতে হবে:
//   - `string(65)` মানে `"65"` নয়! এটি ASCII/Unicode code point 65 অর্থাৎ `"A"` দেয়!
//   - সংখ্যা থেকে স্ট্রিং বানাতে `strconv.Itoa(65)` ব্যবহার করতে হয়।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - **বড় বাগ (Go 1.15+ vet warning):** `string(intVal)` অনেক সময় অজান্তেই ভুল
//   আউটপুট দেয় (যেমন `string(65)` -> `"A"`, `"65"` নয়)। সবসময় `strconv.Itoa`
//   বা `fmt.Sprintf` ব্যবহার করুন।
// - `float64` থেকে `int`-এ কনভার্ট করলে দশমিক অংশ truncate হয় (round নয়): `int(3.9) == 3`।
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/09_Type_Conversion.go
// ============================================================================

import (
	"fmt"
	"strconv"
)

func main() {
	// ১. Numeric conversion (explicit হতেই হবে)
	var a int = 10
	var b int64 = 25
	// sum := a + b -> Compile Error: mismatched types int and int64
	sum := int64(a) + b
	fmt.Printf("int(10) + int64(25) = %d\n", sum)

	// ২. Float থেকে Int (truncation ঘটে)
	pi := 3.99
	truncated := int(pi)
	fmt.Printf("int(3.99) = %d (truncate হয়েছে, round নয়)\n", truncated)

	// ৩. Int থেকে String: সাধারণ ভুল বনাম সঠিক উপায়
	code := 65
	asChar := string(rune(code)) // 'A'
	asText := strconv.Itoa(code) // "65"
	fmt.Printf("rune(65) -> %q | strconv.Itoa(65) -> %q\n", asChar, asText)

	// ৪. String <-> []byte রূপান্তর (নতুন মেমরি অ্যালোকেশন হয়)
	msg := "Hello Go"
	rawBytes := []byte(msg)
	backToStr := string(rawBytes)
	fmt.Printf("[]byte: %v -> string: %q\n", rawBytes, backToStr)
}
