//go:build ignore

package main

// ============================================================================
// বিষয়: Anonymous Structs (ওয়ান-অফ ডেটা, Table-Driven Tests ও JSON ডিকোডিং)
// ============================================================================
// (ক) কী এবং কেন:
// যখন কোনো স্ট্রাক্ট কেবল একটি ফাংশন বা টেস্ট টেবিলের ভেতরে একবার দরকার হয়, তখন
// আলাদা `type` নাম না দিয়ে সরাসরি Anonymous Struct লেখা যায়।
//
// (গ) রান করার কমান্ড:
// go run 04_MAPS_AND_STRUCTS/09_Anonymous_Structs.go
// ============================================================================

import "fmt"

func main() {
	// Table-driven test style
	cases := []struct {
		name string
		a, b int
		want int
	}{
		{name: "positive", a: 2, b: 3, want: 5},
		{name: "negative", a: -1, b: 1, want: 0},
	}

	for _, tc := range cases {
		got := tc.a + tc.b
		fmt.Printf("case=%s got=%d want=%d pass=%v\n", tc.name, got, tc.want, got == tc.want)
	}
}
