//go:build ignore

package main

// ============================================================================
// বিষয়: শর্তসাপেক্ষ প্রবাহ (`if / else if / else` এবং Init Statement)
// ============================================================================
// (ক) কী এবং কেন:
// প্রোগ্রামের সিদ্ধান্ত গ্রহণের জন্য `if / else` ব্যবহৃত হয়। Go-তে `if`-এর শর্তের
// চারপাশে ব্র্যাকেট `()` দেওয়ার প্রয়োজন নেই, তবে `{}` বাধ্যতামূলক।
// এছাড়া Go-তে একটি চমৎকার সুবিধা আছে: **`if` with short statement**!
//
// (খ) কীভাবে কাজ করে:
// `if val, err := doWork(); err != nil { ... }`
// এখানে `val` ও `err` কেবল `if` এবং তার `else` ব্লকের ভেতরেই সীমাবদ্ধ (scoped) থাকে।
// এর ফলে ভেরিয়েবল স্কোপ ছোট থাকে এবং বাইরের ফাংশনের নেমস্পেস পরিষ্কার থাকে।
//
// (গ) FAANG ইন্টারভিউ টিপস (Guard Clauses / Early Return):
// - Google Go Style Guide অনুযায়ী **Happy Path বাম দিকে** রাখুন!
//   নেস্টেড `if { if { if { ... } } }` না লিখে `if err != nil { return err }`
//   দিয়ে আগেই বের হয়ে যান (Guard Clause প্যাটার্ন)। এতে কোডের পাঠযোগ্যতা
//   (readability) অনেক বাড়ে এবং `else` ব্লক প্রায়ই লাগে না।
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/11_If_Else.go
// ============================================================================

import (
	"errors"
	"fmt"
)

func fetchScore(userID int) (int, error) {
	if userID <= 0 {
		return 0, errors.New("অবৈধ ইউজার আইডি")
	}
	return 88, nil
}

// Guard Clause প্যাটার্ন (FAANG প্রোডাকশন স্টাইল)
func evaluateCandidate(userID int) string {
	// শর্ট ইনিট স্টেটমেন্ট: err শুধু এই if-এর স্কোপেই থাকবে
	score, err := fetchScore(userID)
	if err != nil {
		return fmt.Sprintf("ত্রুটি: %v", err)
	}

	if score >= 90 {
		return "Strong Hire (L5+)"
	}
	if score >= 80 {
		return "Hire (L4)"
	}
	return "Needs Improvement"
}

func main() {
	// ১. `if` with short initialization statement
	if n, err := fetchScore(101); err != nil {
		fmt.Println("সমস্যা:", err)
	} else {
		// `n` এখানে `else` ব্লকেও অ্যাক্সেস করা যায়!
		fmt.Printf("প্রাপ্ত স্কোর: %d\n", n)
	}
	// এখানে `n` বা `err` আর অ্যাক্সেসযোগ্য নয় (স্কোপ শেষ)

	// ২. Guard clause-এর ব্যবহার
	fmt.Println("Candidate 101:", evaluateCandidate(101))
	fmt.Println("Candidate -5 :", evaluateCandidate(-5))
}
