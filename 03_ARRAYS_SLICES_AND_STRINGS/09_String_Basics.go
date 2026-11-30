//go:build ignore

package main

// ============================================================================
// বিষয়: String Basics (Immutable UTF-8 বাইট সিকোয়েন্স)
// ============================================================================
// (ক) কী এবং কেন:
// Go-তে `string` হলো **immutable** read-only byte slice, যা ডিফল্টভাবে UTF-8 এনকোডেড।
//
// (খ) FAANG ইন্টারভিউ টিপস:
// - `len("বাংলা")` অক্ষরের সংখ্যা দেয় না—**বাইটের সংখ্যা** দেয়! (প্রতি বাংলা অক্ষর
//   UTF-8-এ সাধারণত ৩ বাইট নেয়)। অক্ষর গুনতে `utf8.RuneCountInString(s)` লাগে।
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/09_String_Basics.go
// ============================================================================

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s1 := "Go"
	s2 := "বাংলা"
	raw := `Raw string: \n এখানে নতুন লাইন হয় না`

	fmt.Printf("%q -> bytes=%d, runes=%d\n", s1, len(s1), utf8.RuneCountInString(s1))
	fmt.Printf("%q -> bytes=%d, runes=%d\n", s2, len(s2), utf8.RuneCountInString(s2))
	fmt.Println(raw)
}
