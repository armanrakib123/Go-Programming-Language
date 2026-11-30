//go:build ignore

package main

// ============================================================================
// বিষয়: `errors.Is` (এরর চেইন জুড়ে Sentinel Error ম্যাচ করা)
// ============================================================================
// (ক) কী এবং কেন:
// `err == ErrNotFound` লিখলে wrapped error-এ তা `false` দেবে! তাই সবসময়
// `errors.Is(err, ErrNotFound)` ব্যবহার করুন; এটি পুরো wrap tree ট্রাভার্স করে।
//
// (গ) রান করার কমান্ড:
// go run 07_ERROR_HANDLING/05_Errors_Is.go
// ============================================================================

import (
	"errors"
	"fmt"
)

var ErrPermissionDenied = errors.New("permission denied")

func readSecret() error {
	return fmt.Errorf("readSecret failed: %w", ErrPermissionDenied)
}

func loadConfig() error {
	if err := readSecret(); err != nil {
		return fmt.Errorf("loadConfig: %w", err)
	}
	return nil
}

func main() {
	err := loadConfig()
	fmt.Println("Direct == ?", err == ErrPermissionDenied)
	fmt.Println("errors.Is ?", errors.Is(err, ErrPermissionDenied))
}
