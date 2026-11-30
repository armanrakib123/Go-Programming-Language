//go:build ignore

package main

// ============================================================================
// বিষয়: Return Values (সিঙ্গেল রিটার্ন ও আর্লি রিটার্ন প্যাটার্ন)
// ============================================================================
// (ক) কী এবং কেন:
// ফাংশন থেকে মান ফেরত পাঠাতে `return` ব্যবহৃত হয়। Go-তে **Early Return**
// (অবৈধ কেসে শুরুতেই রিটার্ন করা) পরিষ্কার ও নেস্টেড-মুক্ত কোডের মূল চাবিকাঠি।
//
// (গ) রান করার কমান্ড:
// go run 02_FUNCTIONS_AND_CLOSURES/03_Return_Values.go
// ============================================================================

import "fmt"

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func classifyScore(score int) string {
	if score < 0 || score > 100 {
		return "অবৈধ স্কোর"
	}
	if score >= 85 {
		return "FAANG রেডি!"
	}
	if score >= 60 {
		return "ভালো, আরও অনুশীলন করুন"
	}
	return "ফাউন্ডেশন শক্ত করুন"
}

func main() {
	fmt.Println("বড় সংখ্যা:", maxInt(42, 99))
	fmt.Println("৯২ স্কোর:", classifyScore(92))
	fmt.Println("-৫ স্কোর:", classifyScore(-5))
}
