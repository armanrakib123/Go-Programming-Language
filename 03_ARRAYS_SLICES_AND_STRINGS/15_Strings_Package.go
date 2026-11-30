//go:build ignore

package main

// ============================================================================
// বিষয়: `strings` প্যাকেজ (প্রোডাকশন টেক্সট প্রসেসিং)
// ============================================================================
// (ক) কী এবং কেন:
// `strings` প্যাকেজে Split, Fields, TrimSpace, Cut, ReplaceAll, HasPrefix ইত্যাদি
// অত্যন্ত দ্রুত ও অ্যালোকেশন-সচেতন ফাংশন রয়েছে। Go 1.18+ এর `strings.Cut`
// অনেক সময় `strings.Split`-এর চেয়ে কম মেমরি খরচ করে!
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/15_Strings_Package.go
// ============================================================================

import (
	"fmt"
	"strings"
)

func main() {
	header := "Authorization: Bearer secret_token_123"
	if key, val, found := strings.Cut(header, ":"); found {
		fmt.Printf("Key=%q, Value=%q\n", strings.TrimSpace(key), strings.TrimSpace(val))
	}

	csvLine := "  go, rust , python  "
	fmt.Println("Fields:", strings.Fields("  one   two\tthree  "))
	fmt.Println("ReplaceAll:", strings.ReplaceAll(strings.TrimSpace(csvLine), " ", ""))
}
