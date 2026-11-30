//go:build ignore

package main

// ============================================================================
// বিষয়: Copy (`copy(dst, src)` — নিরাপদ ক্লোনিং ও বড় অ্যারের মেমরি লিক এড়ানো)
// ============================================================================
// (ক) কী এবং কেন:
// `copy(dst, src)` সবসময় `min(len(dst), len(src))` সংখ্যক উপাদান কপি করে।
// মেমরি লিক ফাঁদ: ১০০ MB ফাইল পড়ে যদি প্রথম ১০ বাইট `header := data[:10]` রেখে দেন,
// তবে `header` পুরো ১০০ MB অ্যারেটাকে GC থেকে আটকে রাখবে! `copy` করে নতুন
// ছোট স্লাইস রাখলে মূল ১০০ MB GC দিয়ে মুক্ত হয়ে যায়।
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/07_Copy.go
// ============================================================================

import "fmt"

func extractHeaderSafely(largePayload []byte) []byte {
	header := make([]byte, 4)
	copy(header, largePayload[:4]) // পুরো largePayload আর মেমরিতে আটকে থাকবে না
	return header
}

func main() {
	src := []int{10, 20, 30, 40}
	dst := make([]int, len(src))
	n := copy(dst, src)
	dst[0] = 999

	fmt.Printf("কপি হয়েছে %d টি উপাদান। src=%v, dst=%v\n", n, src, dst)
	fmt.Println("নিরাপদ হেডার:", string(extractHeaderSafely([]byte("HTTP/1.1 200 OK"))))
}
