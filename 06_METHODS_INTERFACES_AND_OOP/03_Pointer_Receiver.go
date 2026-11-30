//go:build ignore

// ============================================================================
// বিষয়: পয়েন্টার রিসিভার ও Addressability Pitfall (Pointer Receivers)
// ============================================================================
// (a) কী এবং কেন:
//     Pointer Receiver (`func (t *T) Method()`) সরাসরি মূল struct-এর ঠিকানা নেয়,
//     ফলে এর স্টেট পরিবর্তন (mutate) করা যায় এবং কপি করার খরচ বাঁচে।
//
// (b) একটি গুরুত্বপূর্ণ Compile-Time Pitfall:
//     যদি কোনো ইন্টারফেস `I` একটি মেথড চায় যা `*T` পয়েন্টার রিসিভারে ইমপ্লিমেন্ট করা হয়েছে,
//     তাহলে `var i I = T{}` **কম্পাইল এরর** দেবে! কেবল `var i I = &T{}` কাজ করবে।
//     কারণ `T` ভ্যালুটি map বা interface-এর ভেতর থাকলে addressable না-ও হতে পারে।
//
// রান করার কমান্ড: go run 06_METHODS_INTERFACES_AND_OOP/03_Pointer_Receiver.go
// ============================================================================

package main

import "fmt"

type Counter interface {
	Inc()
	Value() int
}

type AtomicLikeCounter struct {
	count int
}

// Inc পয়েন্টার রিসিভার — আসল count বাড়ায়।
func (c *AtomicLikeCounter) Inc() {
	c.count++
}

// Value-ও consistency-র জন্য পয়েন্টার রিসিভার রাখা হয়েছে।
func (c *AtomicLikeCounter) Value() int {
	return c.count
}

func main() {
	// ১. সাধারণ addressable ভ্যারিয়েবলে Go স্বয়ংক্রিয়ভাবে (&c).Inc() করে দেয়:
	c := AtomicLikeCounter{}
	c.Inc()
	c.Inc()
	fmt.Println("সরাসরি struct ভ্যালুতে Inc():", c.Value())

	// ২. ইন্টারফেসে অ্যাসাইন করার সময় `*AtomicLikeCounter` দিতেই হবে:
	var iface Counter = &AtomicLikeCounter{} // বৈধ
	// var bad Counter = AtomicLikeCounter{} // COMPILE ERROR: AtomicLikeCounter does not implement Counter (Inc method has pointer receiver)

	iface.Inc()
	fmt.Println("ইন্টারফেস দিয়ে Value():", iface.Value())

	// ৩. Map-এ থাকা value-ও addressable নয়!
	m := map[string]AtomicLikeCounter{"hits": {count: 5}}
	// m["hits"].Inc() // COMPILE ERROR: cannot call pointer method on m["hits"] (not addressable)
	// সমাধান: map[string]*AtomicLikeCounter ব্যবহার করুন!
	mp := map[string]*AtomicLikeCounter{"hits": {count: 5}}
	mp["hits"].Inc()
	fmt.Println("Map-এ *Counter ব্যবহার করে Inc():", mp["hits"].Value())
}
