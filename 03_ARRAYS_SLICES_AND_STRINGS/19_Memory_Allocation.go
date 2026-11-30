//go:build ignore

package main

// ============================================================================
// বিষয়: Memory Allocation (স্লাইস ও স্ট্রিং অ্যালোকেশন কমানোর কৌশল)
// ============================================================================
// (ক) কী এবং কেন:
// হাই-পারফরম্যান্স Go সার্ভারে (`QPS > 100k`) মেমরি অ্যালোকেশন কমানোই মূল টার্গেট:
//   ১. Preallocate (`make([]T, 0, expectedCap)`)
//   ২. `strings.Builder` ও `bytes.Buffer` পুনঃব্যবহার (`Reset()`)
//   ৩. গরম (hot) পাথে অপ্রয়োজনীয় `string <-> []byte` রূপান্তর এড়ানো।
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/19_Memory_Allocation.go
// ============================================================================

import (
	"fmt"
	"runtime"
)

func main() {
	var m1, m2 runtime.MemStats
	runtime.ReadMemStats(&m1)

	// Preallocated slice: মাত্র ১টি বড় অ্যালোকেশন
	s := make([]int, 0, 10000)
	for i := 0; i < 10000; i++ {
		s = append(s, i)
	}

	runtime.ReadMemStats(&m2)
	fmt.Printf("মোট তৈরি=%d টি আইটেম, TotalAlloc বেড়েছে=%d bytes\n", len(s), m2.TotalAlloc-m1.TotalAlloc)
}
