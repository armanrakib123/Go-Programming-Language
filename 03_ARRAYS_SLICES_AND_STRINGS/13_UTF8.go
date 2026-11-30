//go:build ignore

package main

// ============================================================================
// বিষয়: UTF-8 Encoding ও Validation (`unicode/utf8` প্যাকেজ)
// ============================================================================
// (ক) কী এবং কেন:
// UTF-8 একটি variable-length encoding (১ থেকে ৪ বাইট প্রতি অক্ষর)।
// বাইট-স্ট্রিম বৈধ UTF-8 কিনা যাচাই করতে `utf8.ValidString` এবং একের পর এক
// অক্ষর পড়তে `utf8.DecodeRuneInString` ব্যবহার করা হয়।
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/13_UTF8.go
// ============================================================================

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "Aআ🚀"
	for len(s) > 0 {
		r, size := utf8.DecodeRuneInString(s)
		fmt.Printf("অক্ষর=%c, বাইট সাইজ=%d\n", r, size)
		s = s[size:]
	}

	invalid := string([]byte{0xff, 0xfe, 'a'})
	fmt.Println("Valid UTF-8 ('Aআ🚀'):", utf8.ValidString("Aআ🚀"))
	fmt.Println("Valid UTF-8 (invalid bytes):", utf8.ValidString(invalid))
}
