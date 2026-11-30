//go:build ignore

// ============================================================================
// বিষয়: ফাংশনে পয়েন্টার ব্যবহার (Pointer Parameters & Return Values)
// ============================================================================
// (a) কী এবং কেন:
//     Go-তে সব ফাংশন আর্গুমেন্ট "Pass by Value" নিয়মে কাজ করে।
//     অর্থাৎ ফাংশনে একটি ভ্যারিয়েবল পাঠালে তার একটি কপি তৈরি হয়।
//     যদি আপনি মূল ভ্যারিয়েবল পরিবর্তন করতে চান বা বড় ডেটা কপি করার খরচ বাঁচাতে চান,
//     তাহলে ভ্যারিয়েবলের পয়েন্টার (`*T`) পাঠাতে হয়।
//
// (b) গুরুত্বপূর্ণ FAANG ধারণা:
//     ১. পয়েন্টার পাঠালেও পয়েন্টার ভ্যারিয়েবলটি (মেমোরি অ্যাড্রেস) কপি হয়ে ফাংশনে যায়।
//        তাই ফাংশনের ভেতর `p = &other` করলে caller-এর পয়েন্টার বদলাবে না;
//        শুধুমাত্র `*p = newVal` করলে caller-এর মূল ডেটা বদলাবে!
//     ২. Go-তে ফাংশন থেকে লোকাল ভ্যারিয়েবলের অ্যাড্রেস (`return &localVar`) রিটার্ন করা
//        সম্পূর্ণ বৈধ এবং নিরাপদ! C/C++-এ এটি Dangling Pointer বা Undefined Behavior,
//        কিন্তু Go-তে Escape Analysis এটিকে স্বয়ংক্রিয়ভাবে Heap-এ পাঠিয়ে দেয়।
//
// রান করার কমান্ড: go run 05_POINTERS_AND_MEMORY/05_Pointer_Functions.go
// ============================================================================

package main

import "fmt"

// tryMutateByValue কেবল লোকাল কপি পরিবর্তন করে।
func tryMutateByValue(x int) {
	x = 999
}

// mutateByPointer ঠিকানায় গিয়ে আসল মান পরিবর্তন করে।
func mutateByPointer(x *int) {
	if x == nil {
		return
	}
	*x = 999
}

// reassignPointer দেখায় কেন পয়েন্টার নিজেও pass-by-value।
func reassignPointer(p *int) {
	local := 555
	p = &local // শুধু লোকাল প্যারামিটার `p`-কে বদলায়, caller-এর পয়েন্টার নয়!
	_ = p
}

// swap দুটি ভ্যারিয়েবলের মান বদলায়।
func swap(a, b *int) {
	*a, *b = *b, *a
}

// newCounter একটি লোকাল ভ্যারিয়েবলের পয়েন্টার রিটার্ন করে (Go-তে সম্পূর্ণ নিরাপদ!)।
func newCounter(start int) *int {
	count := start // Escape analysis এটিকে Heap-এ allocate করবে
	return &count
}

func main() {
	num := 10
	tryMutateByValue(num)
	fmt.Println("tryMutateByValue-এর পর num:", num) // 10

	mutateByPointer(&num)
	fmt.Println("mutateByPointer-এর পর num:", num) // 999

	p := &num
	reassignPointer(p)
	fmt.Println("reassignPointer-এর পর *p:", *p) // 999 (555 নয়!)

	x, y := 1, 2
	swap(&x, &y)
	fmt.Printf("swap-এর পর: x=%d, y=%d\n", x, y)

	c := newCounter(42)
	*c++
	fmt.Println("Heap-এ escaped counter:", *c) // 43
}
