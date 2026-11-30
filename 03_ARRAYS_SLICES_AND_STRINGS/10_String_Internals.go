//go:build ignore

package main

// ============================================================================
// বিষয়: String Internals (16-byte StringHeader: Pointer + Length)
// ============================================================================
// (ক) কী এবং কেন:
// `string` মেমরিতে ১৬ বাইটের (Pointer + Len) হেডার। ইমিউটেবল হওয়ায় সাবস্ট্রিং
// `s[0:3]` কোনো নতুন মেমরি কপি করে না, বরং মূল বাইটের ওপর পয়েন্টার দেয় (O(1))।
// তবে `[]byte(s)` বা `string(b)` কনভার্সন মেমরি কপি করে (কম্পাইলার কিছু অপ্টিমাইজেশন
// ছাড়া)।
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/10_String_Internals.go
// ============================================================================

import (
	"fmt"
	"unsafe"
)

func main() {
	s := "Hello, FAANG!"
	fmt.Println("StringHeader size (bytes):", unsafe.Sizeof(s))
	sub := s[:5] // O(1) slice of underlying read-only bytes
	fmt.Println("sub:", sub)
}
