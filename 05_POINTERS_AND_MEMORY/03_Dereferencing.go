//go:build ignore

// ============================================================================
// বিষয়: ডিরেফারেন্সিং (Dereferencing - `*` অপারেটর)
// ============================================================================
// (a) কী এবং কেন:
//     `*` অপারেটর দুটি ভিন্ন জায়গায় ব্যবহৃত হয়:
//     ১. টাইপের আগে (`*int`): এটি একটি pointer type বোঝায়।
//     ২. পয়েন্টার ভ্যারিয়েবলের আগে (`*p`): এটি dereference operator — অর্থাৎ পয়েন্টারের
//        ভেতরে থাকা মেমোরি ঠিকানায় গিয়ে আসল মানটি পড়ে বা পরিবর্তন করে।
//
// (b) Go-এর বিশেষ সুবিধা — Automatic Dereferencing:
//     C/C++-এ struct পয়েন্টারের ফিল্ড অ্যাক্সেস করতে `p->field` বা `(*p).field` লিখতে হয়।
//     Go-তে কম্পাইলার স্বয়ংক্রিয়ভাবে `p.field`-কে `(*p).field`-এ রূপান্তর করে।
//
// (c) FAANG ইন্টারভিউ টিপস:
//     - Dereference করার আগে পয়েন্টার `nil` কিনা তা চেক না করলে runtime panic
//       (`invalid memory address or nil pointer dereference`) ঘটে।
//     - Slice/Map নিজেই reference-like header, তাই `*slice` খুব কম ক্ষেত্রেই দরকার হয়
//       (যেমন ফাংশনের ভেতর থেকে caller-এর slice header-ই বদলাতে চাইলে)।
//
// রান করার কমান্ড: go run 05_POINTERS_AND_MEMORY/03_Dereferencing.go
// ============================================================================

package main

import "fmt"

type ServerConfig struct {
	Host string
	Port int
}

func main() {
	// ১. মৌলিক ডিরেফারেন্সিং
	balance := 5000
	ptr := &balance

	// পড়া (Read via dereference)
	fmt.Printf("বর্তমান ব্যালেন্স: %d\n", *ptr)

	// লেখা (Write via dereference)
	*ptr += 1500
	fmt.Printf("ডিপোজিটের পর ব্যালেন্স: %d\n", balance)

	// ২. Struct পয়েন্টারে স্বয়ংক্রিয় ডিরেফারেন্সিং
	cfg := &ServerConfig{Host: "localhost", Port: 8080}

	// নিচের দুটি লাইন সম্পূর্ণ সমতুল্য:
	(*cfg).Port = 9090
	cfg.Host = "127.0.0.1" // Go-এর ergonomic automatic dereference

	fmt.Printf("সার্ভার কনফিগ: %+v\n", *cfg)

	// ৩. দুই পয়েন্টারের মান সোয়াপ বনাম ঠিকানা সোয়াপ (Classic Interview Trap!)
	a, b := 10, 20
	pa, pb := &a, &b

	// ঠিকানা সোয়াপ (a ও b অপরিবর্তিত থাকে)
	pa, pb = pb, pa
	fmt.Printf("ঠিকানা সোয়াপ -> a=%d, b=%d, *pa=%d, *pb=%d\n", a, b, *pa, *pb)

	// মান সোয়াপ (a ও b আসলেই বদলে যায়)
	*pa, *pb = *pb, *pa
	fmt.Printf("মান সোয়াপ -> a=%d, b=%d, *pa=%d, *pb=%d\n", a, b, *pa, *pb)
}
