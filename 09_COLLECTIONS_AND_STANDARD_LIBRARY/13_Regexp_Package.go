//go:build ignore

package main

// ============================================================================
// বিষয়: `regexp` প্যাকেজ (RE2 ইঞ্জিন — O(n) Guaranteed, ReDoS নিরাপদ!)
// ============================================================================
// (খ) FAANG টিপস:
// Go-এর `regexp` Google-এর RE2 অ্যালগরিদম ব্যবহার করে, তাই এটি Backtracking করে
// না এবং ReDoS (Regular Expression Denial of Service) আক্রমণ থেকে সুরক্ষিত।
// Regex সবসময় প্যাকেজ লেভেলে একবার `regexp.MustCompile` করুন, লুপের ভেতর নয়!
//
// (গ) রান করার কমান্ড:
// go run 09_COLLECTIONS_AND_STANDARD_LIBRARY/13_Regexp_Package.go
// ============================================================================

import (
	"fmt"
	"regexp"
)

var emailRe = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func main() {
	fmt.Println("valid?", emailRe.MatchString("engineer@google.com"))
	fmt.Println("valid?", emailRe.MatchString("bad@@email"))
}
