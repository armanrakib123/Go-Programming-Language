//go:build ignore

package main

// ============================================================================
// বিষয়: String Operations (Concatenation, Slicing, Comparison)
// ============================================================================
// (ক) কী এবং কেন:
// ছোট ২-৩টি স্ট্রিং জোড়া দিতে `+` বা `fmt.Sprintf` ঠিক আছে, তবে লুপের ভেতর `+`
// ব্যবহার করলে প্রতি ধাপে নতুন স্ট্রিং অ্যালোকেট হয়ে O(n^2) হয়ে যায়!
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/14_String_Operations.go
// ============================================================================

import (
	"fmt"
	"strings"
)

func main() {
	a, b := "Google", "Go"
	fmt.Println("সমান?", a == b, "| তুলনা (a > b):", a > b)
	fmt.Println("Case-insensitive equal:", strings.EqualFold("FAANG", "faang"))

	parts := []string{"user", "order", "payment"}
	joined := strings.Join(parts, "/")
	fmt.Println("Joined path:", joined)
}
