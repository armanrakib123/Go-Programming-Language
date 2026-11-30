//go:build ignore

package main

// ============================================================================
// বিষয়: Encapsulation (প্যাকেজ-লেভেল অ্যাক্সেস কন্ট্রোল ও ভ্যালিডেশন)
// ============================================================================
// (ক) কী এবং কেন:
// Go-তে `private` বা `protected` কীওয়ার্ড নেই। এর বদলে identifier-এর প্রথম অক্ষর:
//   - Capital (বড় হাতের অক্ষর): Exported (প্যাকেজের বাইরে থেকে অ্যাক্সেসযোগ্য)
//   - Lowercase (ছোট হাতের অক্ষর): Unexported (শুধু একই প্যাকেজের ভেতরে সীমাবদ্ধ)
//
// (খ) FAANG ইন্টারভিউ টিপস:
// - সবসময় `NewAccount(...)` ধরনের constructor দিয়ে অবজেক্ট তৈরি করুন এবং sensitive
//   ফিল্ড lowercase রেখে getter/setter বা domain method (Deposit/Withdraw) দিয়ে
//   invariant রক্ষা করুন।
//
// (গ) রান করার কমান্ড:
// go run 06_METHODS_INTERFACES_AND_OOP/13_Encapsulation.go
// ============================================================================

import (
	"errors"
	"fmt"
)

type BankAccount struct {
	Owner   string  // Exported ফিল্ড
	balance float64 // Unexported: বাইরে থেকে সরাসরি পরিবর্তন করা উচিত নয়
}

func NewBankAccount(owner string, initial float64) (*BankAccount, error) {
	if initial < 0 {
		return nil, errors.New("প্রাথমিক ব্যালেন্স নেগেটিভ হতে পারে না")
	}
	return &BankAccount{Owner: owner, balance: initial}, nil
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("জমার পরিমাণ শূন্যের চেয়ে বেশি হতে হবে")
	}
	a.balance += amount
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 || amount > a.balance {
		return errors.New("অপর্যাপ্ত ব্যালেন্স বা অবৈধ পরিমাণ")
	}
	a.balance -= amount
	return nil
}

func (a *BankAccount) Balance() float64 {
	return a.balance
}

func main() {
	acc, err := NewBankAccount("রাফি", 1000)
	if err != nil {
		fmt.Println("ত্রুটি:", err)
		return
	}
	_ = acc.Deposit(500)
	if err := acc.Withdraw(2000); err != nil {
		fmt.Println("উত্তোলন ব্যর্থ:", err)
	}
	fmt.Printf("%s-এর বর্তমান ব্যালেন্স: %.2f টাকা\n", acc.Owner, acc.Balance())
}
