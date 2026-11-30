//go:build ignore

package main

// ============================================================================
// বিষয়: `strings.Builder` (O(n) সময়ে দ্রুত স্ট্রিং বিল্ডিং)
// ============================================================================
// (ক) কী এবং কেন:
// লুপে `+` দিয়ে স্ট্রিং জোড়া লাগালে সময় লাগে O(n^2) এবং অনেক মেমরি আবর্জনা তৈরি হয়।
// `strings.Builder` ভেতরে `[]byte` বাফার ব্যবহার করে ও `Grow(n)` দিয়ে একবারে
// মেমরি নেয়, ফলে সময় লাগে **O(n)** এবং শেষ `String()` কল Zero-Copy (`unsafe`)।
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/18_String_Builder.go
// ============================================================================

import (
	"fmt"
	"strings"
)

func buildCSV(items []string) string {
	var b strings.Builder
	b.Grow(len(items) * 8) // আনুমানিক ক্যাপাসিটি আগেই রিজার্ভ করা
	for i, item := range items {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(item)
	}
	return b.String()
}

func main() {
	fmt.Println(buildCSV([]string{"google", "meta", "amazon", "apple"}))
}
