//go:build ignore

package main

// ============================================================================
// বিষয়: Bytes (`byte` = `uint8` ও `bytes` প্যাকেজ)
// ============================================================================
// (ক) কী এবং কেন:
// নেটওয়ার্ক I/O, ফাইল ও এনক্রিপশনে সবকিছু `[]byte` (mutable byte slice) হিসেবে
// কাজ করে, কারণ `string` পরিবর্তনযোগ্য নয়।
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/12_Bytes.go
// ============================================================================

import (
	"bytes"
	"fmt"
)

func main() {
	b := []byte("hello faang")
	b[0] = 'H' // Mutable!
	fmt.Println("বদলানো স্ট্রিং:", string(b))

	var buf bytes.Buffer
	buf.WriteString("Status: ")
	buf.WriteString("200 OK")
	fmt.Println("Buffer:", buf.String())
	fmt.Println("Contains 'faang'?", bytes.Contains(b, []byte("faang")))
}
