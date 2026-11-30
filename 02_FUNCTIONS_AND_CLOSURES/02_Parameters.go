//go:build ignore

package main

// ============================================================================
// বিষয়: Parameters ও Pass-by-Value (Go-তে সবকিছুই Value হিসেবে পাস হয়)
// ============================================================================
// (ক) কী এবং কেন:
// Go-তে সব ফাংশন আর্গুমেন্ট **Pass-by-Value** (কপি হয়ে যায়)।
//   - `int`, `struct`, `array`: পুরো ডেটা কপি হয়।
//   - `slice`, `map`, `channel`, `pointer`: হেডার বা মেমরি অ্যাড্রেস কপি হয়, তাই
//     ভেতরের underlying ডেটা পরিবর্তন করলে বাইরেও প্রভাব পড়ে।
//
// (গ) রান করার কমান্ড:
// go run 02_FUNCTIONS_AND_CLOSURES/02_Parameters.go
// ============================================================================

import "fmt"

func tryModifyInt(x int) {
	x = 999 // কেবল লোকাল কপি বদলায়
}

func modifySlice(s []int) {
	if len(s) > 0 {
		s[0] = 999 // underlying array-তে পরিবর্তন হয়
	}
}

func modifyViaPointer(x *int) {
	*x = 999 // মূল মেমরি ঠিকানায় মান বদলায়
}

func main() {
	n := 10
	tryModifyInt(n)
	fmt.Println("tryModifyInt-এর পর n:", n)

	modifyViaPointer(&n)
	fmt.Println("modifyViaPointer-এর পর n:", n)

	nums := []int{1, 2, 3}
	modifySlice(nums)
	fmt.Println("modifySlice-এর পর nums:", nums)
}
