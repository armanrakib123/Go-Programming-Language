//go:build ignore

package main

// ============================================================================
// বিষয়: `unicode` প্যাকেজ (অক্ষর শ্রেণিবিন্যাস: Letter, Digit, Space)
// ============================================================================
// (ক) কী এবং কেন:
// CP বা পার্সার লেখার সময় একটি `rune` অক্ষর নাকি সংখ্যা নাকি স্পেস তা যাচাই করতে
// `unicode.IsLetter`, `unicode.IsDigit`, `unicode.IsSpace` ব্যবহৃত হয় (ASCII-এর
// পাশাপাশি বাংলা ও অন্যান্য Unicode অক্ষরও সাপোর্ট করে)।
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/17_Unicode.go
// ============================================================================

import (
	"fmt"
	"unicode"
)

func main() {
	sample := "Go2026! অ"
	for _, r := range sample {
		fmt.Printf("%c -> Letter=%v, Digit=%v, Space=%v\n",
			r, unicode.IsLetter(r), unicode.IsDigit(r), unicode.IsSpace(r))
	}
}
