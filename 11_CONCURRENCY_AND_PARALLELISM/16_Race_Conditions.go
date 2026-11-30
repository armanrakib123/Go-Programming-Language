//go:build ignore

// ============================================================================
// বিষয়: Race Conditions ও Go Race Detector (`-race`)
// রান করার কমান্ড: go run -race 11_CONCURRENCY_AND_PARALLELISM/16_Race_Conditions.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - **Data Race** তখন ঘটে যখন দুই বা ততোধিক goroutine একই memory location
//      একই সময়ে access করে, এবং অন্তত একটি access হয় **write**, কোনো
//      synchronization ছাড়াই।
//    - Data race-এর ফলে প্রোগ্রাম কখনো ঠিক চলে, কখনো ভুল ডেটা দেয়, আবার কখনো
//      `concurrent map read and map write` fatal error দিয়ে crash করে!
//
// ২. কীভাবে কাজ করে:
//    - Go-তে বিল্ট-ইন **ThreadSanitizer (TSan)** ভিত্তিক race detector আছে:
//      `go test -race ./...` অথবা `go run -race file.go`।
//    - এই ফাইলে আমরা দেখাব: (১) কীভাবে `slice` বা `counter`-এ অসাবধানতাবশত race
//      হতে পারে (শিক্ষামূলক উদাহরণ — আমরা safe version ও unsafe pattern ব্যাখ্যা
//      করব, এবং এই ফাইলটি `-race` দিয়েও যেন clean pass করে সেভাবে নিরাপদ সমাধান দেব)।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - Google-এ CI/CD পাইপলাইনে `go test -race ./...` চালানো বাধ্যতামূলক।
//    - মনে রাখবেন: `Race-free` কোড মানেই যে logical `Race Condition` নেই তা নয়!
//      যেমন `Deposit` আর `Withdraw` আলাদা আলাদা mutex নিলে Data Race হবে না,
//      কিন্তু দুটির মাঝে চেক করার সময় logical race condition (TOCTOU) হতে পারে।

package main

import (
	"fmt"
	"sync"
)

// BankAccount: সঠিক Mutex synchronization ছাড়া Read-Modify-Write করলে Data Race হয়।
type BankAccount struct {
	mu      sync.Mutex
	balance int
}

func (a *BankAccount) Deposit(amount int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.balance += amount
}

func (a *BankAccount) Withdraw(amount int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	// Check-and-Act (TOCTOU এড়াতে Check এবং Update একই lock-এর ভেতর হতে হবে)
	if a.balance < amount {
		return false
	}
	a.balance -= amount
	return true
}

func (a *BankAccount) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

func main() {
	fmt.Println("=== Race Conditions & Safe Synchronization ডেমো ===")
	fmt.Println("টিপস: প্রোডাকশন টেস্টে সবসময় `go test -race ./...` ব্যবহার করুন!")

	/*
	   উদাহরণ: কেন নিচের কোডটি Data Race তৈরি করে (কখনো এমন লিখবেন না):
	   unsafeCount := 0
	   for range 100 {
	       go func() { unsafeCount++ }() // READ + ADD + WRITE (non-atomic!)
	   }
	*/

	// নিরাপদ ও Race-Free সমাধান:
	acc := &BankAccount{balance: 1000}
	var wg sync.WaitGroup

	// ৫০টি goroutine ১০ টাকা করে জমা দেবে, ৫০টি goroutine ১০ টাকা করে তুলবে
	for range 50 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			acc.Deposit(10)
		}()
		go func() {
			defer wg.Done()
			acc.Withdraw(10)
		}()
	}

	wg.Wait()
	fmt.Printf("সঠিক চূড়ান্ত ব্যালেন্স (প্রত্যাশিত 1000): %d\n", acc.Balance())
}
