//go:build ignore

package main

// ============================================================================
// বিষয়: Bcrypt ও Cost Factor (প্রোডাকশনে পাসওয়ার্ড সুরক্ষা)
// ============================================================================
// (ক) প্রোডাকশন ব্যবহার:
// আসল সার্ভারে ব্যবহার করুন: `golang.org/x/crypto/bcrypt` (বা Argon2id):
//   hash, err := bcrypt.GenerateFromPassword([]byte(pw), 12) // cost 12 (~250ms)
//   err = bcrypt.CompareHashAndPassword(hash, []byte(pw))
// সতর্কতা: bcrypt কেবল প্রথম **72 bytes** পর্যন্ত পাসওয়ার্ড পড়ে!
//
// (গ) রান করার কমান্ড:
// go run 16_AUTHENTICATION_AND_SECURITY/04_Bcrypt.go
// ============================================================================

import (
	"fmt"
	"time"
)

func main() {
	const cost = 12
	iterations := 1 << cost
	start := time.Now()
	fmt.Printf("Bcrypt Cost=%d -> %d key-setup rounds (~250ms target on modern CPU)\n", cost, iterations)
	fmt.Println("Note: প্রোডাকশনে cost এমন রাখুন যেন প্রতিটি লগইনে ১০০-৩০০ms সময় লাগে।")
	_ = start
}
