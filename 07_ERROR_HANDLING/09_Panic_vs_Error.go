//go:build ignore

package main

// ============================================================================
// বিষয়: Panic vs Error (কখন `error` রিটার্ন করবেন আর কখন `panic`?)
// ============================================================================
// (ক) কী এবং কেন:
// - `error`: প্রত্যাশিত ব্যর্থতা (invalid user input, network timeout, file missing)।
// - `panic`: অসম্ভব প্রোগ্রামার বাগ বা অসংশোধনযোগ্য স্টার্টআপ ব্যর্থতা (যেমন `regexp.MustCompile`,
//   nil dependency ইনজেকশন, index out of range)।
//
// (খ) FAANG ইন্টারভিউ টিপস:
// - পাবলিক লাইব্রেরি প্যাকেজ থেকে কখনো `panic` বাইরে ছাড়বেন না; সবসময় `error` রিটার্ন করুন!
//
// (গ) রান করার কমান্ড:
// go run 07_ERROR_HANDLING/09_Panic_vs_Error.go
// ============================================================================

import (
	"errors"
	"fmt"
)

func parsePort(p int) (int, error) {
	if p < 1 || p > 65535 {
		return 0, errors.New("পোর্ট ১-৬৫৫৩৫ এর মধ্যে হতে হবে")
	}
	return p, nil
}

func mustPositive(n int) int {
	if n <= 0 {
		panic(fmt.Sprintf("programmer invariant violated: n=%d", n))
	}
	return n
}

func main() {
	if _, err := parsePort(70000); err != nil {
		fmt.Println("প্রত্যাশিত error:", err)
	}
	fmt.Println("MustPositive(5):", mustPositive(5))
}
