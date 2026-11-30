//go:build ignore

package main

// ============================================================================
// বিষয়: `strconv` প্যাকেজ (String ↔ Primitive টাইপ রূপান্তর)
// ============================================================================
// (ক) কী এবং কেন:
// কমন মিসটেক: `string(65)` মানে `"65"` নয়, বরং ASCII অক্ষর `"A"`! সংখ্যাকে
// স্ট্রিংয়ে রূপান্তর করতে সবসময় `strconv.Itoa` বা `strconv.FormatInt` ব্যবহার করুন।
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/16_Strconv_Package.go
// ============================================================================

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println("string(65) =", string(rune(65)), "| strconv.Itoa(65) =", strconv.Itoa(65))

	n, err := strconv.Atoi("2026")
	fmt.Println("Atoi:", n, err)

	pi, _ := strconv.ParseFloat("3.14159", 64)
	flag, _ := strconv.ParseBool("true")
	fmt.Printf("pi=%.5f, flag=%v, base16=%s\n", pi, flag, strconv.FormatInt(255, 16))
}
