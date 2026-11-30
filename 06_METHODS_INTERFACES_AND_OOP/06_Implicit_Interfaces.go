//go:build ignore

// ============================================================================
// বিষয়: Implicit Interfaces (Duck Typing at Compile Time)
// ============================================================================
// (a) কী এবং কেন:
//     Java/C#-এ `class MyReader implements ThirdPartyInterface` লিখতে হয়, ফলে
//     প্রডিউসার প্যাকেজ ও কনজিউমার প্যাকেজের মধ্যে টাইট কাপলিং (tight coupling) তৈরি হয়।
//     Go-তে **Implicit Interfaces** থাকার ফলে:
//     ১. প্রডিউসার আগে struct লেখে — ইন্টারফেস সম্পর্কে তার জানার দরকারই নেই!
//     ২. কনজিউমার তার নিজের প্রয়োজনমতো ছোট ইন্টারফেস ডিফাইন করে।
//     ৩. এমনকি থার্ড-পার্টি প্যাকেজের (যেমন `os.File` বা `sql.DB`) জন্যও আপনি নিজের
//        প্যাকেজে মক/ইন্টারফেস বানাতে পারেন, তাদের কোডে হাত না দিয়েই!
//
// (b) FAANG ইন্টারভিউ টিপস:
//     - "Define interfaces where they are used (consumer side), not where they are implemented."
//     - এতে ইউনিট টেস্টিংয়ে মকিং (mocking) অত্যন্ত সহজ হয়।
//
// রান করার কমান্ড: go run 06_METHODS_INTERFACES_AND_OOP/06_Implicit_Interfaces.go
// ============================================================================

package main

import "fmt"

// --- ধরুন এটি একটি থার্ড-পার্টি প্যাকেজ (`stripe_sdk`) যা আমরা এডিট করতে পারি না ---
type StripeClient struct {
	APIKey string
}

func (s *StripeClient) Charge(amountCents int64) string {
	return fmt.Sprintf("stripe_txn_%d", amountCents)
}

func (s *StripeClient) Refund(txnID string) bool {
	return true
}

// --- এটি আমাদের নিজের `checkout` সার্ভিস প্যাকেজ ---
// আমাদের কেবল `Charge` মেথডটাই দরকার (Refund নয়)।
// তাই আমরা আমাদের নিজস্ব ছোট ইন্টারফেস ডিফাইন করলাম!
type PaymentCharger interface {
	Charge(amountCents int64) string
}

type CheckoutService struct {
	charger PaymentCharger
}

func (cs *CheckoutService) PlaceOrder(totalCents int64) {
	txn := cs.charger.Charge(totalCents)
	fmt.Println("অর্ডার সফল! ট্রানজেকশন আইডি:", txn)
}

// ইউনিট টেস্টের জন্য একদম সহজ Fake/Mock implementation:
type FakeCharger struct{}

func (f FakeCharger) Charge(amountCents int64) string {
	return "fake_test_txn_001"
}

func main() {
	// ১. প্রোডাকশন: StripeClient স্বয়ংক্রিয়ভাবে PaymentCharger স্যাটিসফাই করে!
	prodCheckout := CheckoutService{charger: &StripeClient{APIKey: "sk_live_123"}}
	prodCheckout.PlaceOrder(5000)

	// ২. টেস্ট: কোনো মকিং লাইব্রেরি ছাড়াই FakeCharger বসিয়ে দিলাম!
	testCheckout := CheckoutService{charger: FakeCharger{}}
	testCheckout.PlaceOrder(5000)
}
