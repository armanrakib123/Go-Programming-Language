//go:build ignore

package main

// ============================================================================
// বিষয়: `errors.New` এবং Sentinel Errors
// ============================================================================
// (ক) কী এবং কেন:
// সরল, স্থির (static) এরর তৈরি করতে `errors.New("...")` ব্যবহার হয়।
// প্যাকেজ লেভেলে `var ErrNotFound = errors.New("not found")` হিসেবে ডিক্লেয়ার করলে
// তাকে **Sentinel Error** বলে (যেমন `io.EOF`, `sql.ErrNoRows`)।
//
// (গ) রান করার কমান্ড:
// go run 07_ERROR_HANDLING/02_Errors_New.go
// ============================================================================

import (
	"errors"
	"fmt"
)

var (
	ErrUserNotFound = errors.New("ইউজার পাওয়া যায়নি")
	ErrUnauthorized = errors.New("অনুমতি নেই")
)

func findUser(id int) (string, error) {
	if id <= 0 {
		return "", ErrUnauthorized
	}
	if id != 1 {
		return "", ErrUserNotFound
	}
	return "আরিফ", nil
}

func main() {
	for _, id := range []int{-1, 42, 1} {
		name, err := findUser(id)
		if err != nil {
			fmt.Printf("id=%d -> এরর: %v\n", id, err)
			continue
		}
		fmt.Printf("id=%d -> পাওয়া গেছে: %s\n", id, name)
	}
}
