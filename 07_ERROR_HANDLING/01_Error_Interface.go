//go:build ignore

package main

// ============================================================================
// বিষয়: Error Interface (`type error interface { Error() string }`)
// ============================================================================
// (ক) কী এবং কেন:
// Go-তে `error` কোনো ম্যাজিক কীওয়ার্ড নয়, এটি বিল্ট-ইন `universe` ব্লকের একটি
// সাধারণ interface! যেকোনো টাইপে `Error() string` মেথড থাকলেই সেটি `error`।
// Rust-এর `Result<T, E>`-এর মতো Go-তেও error হলো রিটার্ন ভ্যালু, exception নয়।
//
// (গ) রান করার কমান্ড:
// go run 07_ERROR_HANDLING/01_Error_Interface.go
// ============================================================================

import "fmt"

type ValidationError struct {
	Field   string
	Message string
}

func (v ValidationError) Error() string {
	return fmt.Sprintf("ভ্যালিডেশন ত্রুটি [%s]: %s", v.Field, v.Message)
}

func registerUser(age int) error {
	if age < 18 {
		return ValidationError{Field: "age", Message: "বয়স অন্তত ১৮ হতে হবে"}
	}
	return nil
}

func main() {
	if err := registerUser(15); err != nil {
		fmt.Println(err)
	}
}
