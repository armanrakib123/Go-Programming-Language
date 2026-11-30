//go:build ignore

package main

// ============================================================================
// বিষয়: Runes (`rune` = `int32` Unicode Code Point)
// ============================================================================
// (ক) কী এবং কেন:
// `rune` হলো `int32`-এর alias, যা একটি সম্পূর্ণ Unicode অক্ষর (Code Point) নির্দেশ করে।
// `for _, r := range str` লুপ স্বয়ংক্রিয়ভাবে UTF-8 ডিকোড করে প্রতিটি `rune` দেয়!
// আর সাধারণ `for i := 0; i < len(str); i++` দেয় প্রতিটি `byte` (`uint8`)!
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/11_Runes.go
// ============================================================================

import "fmt"

func reverseRunes(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func main() {
	word := "Go🚀বাংলা"
	for idx, r := range word {
		fmt.Printf("byteIdx=%2d, rune=%c, codePoint=%U\n", idx, r, r)
	}
	fmt.Println("সঠিক Unicode রিভার্স:", reverseRunes(word))
}
