//go:build ignore

// ============================================================================
// বিষয়: ইন্টারফেস বেসিক্স ও ইন্টারনাল `(Type, Value)` টাপল
// ============================================================================
// (a) কী এবং কেন:
//     ইন্টারফেস হলো কিছু মেথডের সেট (Behavior Contract)। এটি বলে দেয় একটি টাইপ
//     "কী করতে পারে", এটি "কী দিয়ে তৈরি" তা নয়।
//
// (b) ইন্টারনাল মেমোরি রিপ্রেজেন্টেশন (`iface` — ২টি ওয়ার্ড / ১৬ বাইট):
//     Go রানটাইমে প্রতিটি non-empty interface ভ্যারিয়েবল ২টি পয়েন্টার ধরে রাখে:
//     `+-------------------+-------------------+`
//     `|  itable (Type)    |   data (Value)    |`
//     `+-------------------+-------------------+`
//     ১. **Concrete Type** (এবং মেথড টেবিল `itab`)
//     ২. **Concrete Value**-এর পয়েন্টার
//
// (c) Google Go Proverbs:
//     - "The bigger the interface, the weaker the abstraction." (Rob Pike)
//     - "Accept interfaces, return structs." (Consumer-side interface pattern)
//
// রান করার কমান্ড: go run 06_METHODS_INTERFACES_AND_OOP/04_Interfaces.go
// ============================================================================

package main

import "fmt"

// Notifier একটি ছোট, ফোকাসড ১-মেথডের ইন্টারফেস (Go-এর আদর্শ ডিজাইন)।
type Notifier interface {
	Notify(msg string) error
}

type EmailNotifier struct {
	Address string
}

func (e EmailNotifier) Notify(msg string) error {
	fmt.Printf("[Email -> %s]: %s\n", e.Address, msg)
	return nil
}

type SMSNotifier struct {
	Phone string
}

func (s SMSNotifier) Notify(msg string) error {
	fmt.Printf("[SMS -> %s]: %s\n", s.Phone, msg)
	return nil
}

// SendAlert ইন্টারফেস গ্রহণ করে (decoupled design)।
func SendAlert(n Notifier, alert string) {
	if err := n.Notify(alert); err != nil {
		fmt.Println("Error:", err)
	}
}

func main() {
	email := EmailNotifier{Address: "dev@company.com"}
	sms := SMSNotifier{Phone: "+8801700000000"}

	// একই ফাংশন ভিন্ন ভিন্ন concrete implementation চালাতে পারে
	SendAlert(email, "সার্ভার CPU ৯০% অতিক্রম করেছে!")
	SendAlert(sms, "ডেটাবেস কানেকশন ফেইল করেছে!")

	// ইন্টারফেসের Concrete Type ও Value প্রিন্ট করে দেখা (%T এবং %v)
	var n Notifier = email
	fmt.Printf("Interface tuple -> Type: %T, Value: %+v\n", n, n)
}
