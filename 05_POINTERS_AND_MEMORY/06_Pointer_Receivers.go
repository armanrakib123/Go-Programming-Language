//go:build ignore

// ============================================================================
// বিষয়: পয়েন্টার রিসিভার বনাম ভ্যালু রিসিভার (Pointer Receivers Preview)
// ============================================================================
// (a) কী এবং কেন:
//     Struct-এর মেথড লেখার সময় দুটি পছন্দ থাকে:
//     - Value Receiver: `func (b BankAccount) Balance() int` -> কপির উপর কাজ করে।
//     - Pointer Receiver: `func (b *BankAccount) Deposit(amt int)` -> আসল struct-এ কাজ করে।
//
// (b) কখন Pointer Receiver ব্যবহার করবেন (Google Go Style Guide):
//     ১. মেথডকে receiver-এর state পরিবর্তন (mutate) করতে হলে।
//     ২. Struct-টি বড় হলে (প্রতিটি মেথড কলে কপি করার খরচ বাঁচাতে)।
//     ৩. Consistency: একটি মেথড pointer receiver হলে, বাকি সব মেথডও pointer receiver হওয়া উচিত।
//     ৪. Struct-এর ভেতর `sync.Mutex` বা `sync.WaitGroup` থাকলে অবশ্যই pointer receiver
//        (কারণ Mutex কপি করা মারাত্মক বাগ তৈরি করে)।
//
// রান করার কমান্ড: go run 05_POINTERS_AND_MEMORY/06_Pointer_Receivers.go
// ============================================================================

package main

import (
	"fmt"
	"sync"
)

type BankAccount struct {
	mu      sync.Mutex // Mutex থাকায় এই struct কখনোই value হিসেবে কপি করা যাবে না
	Owner   string
	balance int
}

// Deposit পয়েন্টার রিসিভার ব্যবহার করে আসল অ্যাকাউন্টের ব্যালেন্স বাড়ায়।
func (a *BankAccount) Deposit(amount int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if amount > 0 {
		a.balance += amount
	}
}

// Balance কনসিস্টেন্সির জন্য পয়েন্টার রিসিভার ব্যবহার করছে (এবং Mutex লক করছে)।
func (a *BankAccount) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

func main() {
	// Go-তে `acc` একটি value হলেও, `acc.Deposit(500)` লিখলে কম্পাইলার
	// স্বয়ংক্রিয়ভাবে `(&acc).Deposit(500)` করে দেয় (যদি `acc` addressable হয়)।
	acc := BankAccount{Owner: "রাহাত", balance: 1000}
	acc.Deposit(500)
	fmt.Printf("%s-এর অ্যাকাউন্ট ব্যালেন্স: %d টাকা\n", acc.Owner, acc.Balance())

	// পয়েন্টার হিসেবে তৈরি করা (সবচেয়ে প্রচলিত ও নিরাপদ উপায় যখন Mutex থাকে)
	accPtr := &BankAccount{Owner: "মিম", balance: 2000}
	accPtr.Deposit(750)
	fmt.Printf("%s-এর অ্যাকাউন্ট ব্যালেন্স: %d টাকা\n", accPtr.Owner, accPtr.Balance())
}
