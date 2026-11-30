//go:build ignore

package main

// ============================================================================
// বিষয়: Recover প্যাটার্ন — সার্ভারকে ক্র্যাশ থেকে বাঁচানো (Panic Recovery)
// ============================================================================
// (ক) কী এবং কেন:
// `recover()` হলো Go-এর বিল্ট-ইন ফাংশন যা `panic` হওয়া goroutine-কে পুনরায়
// নিয়ন্ত্রণে আনে। HTTP বা gRPC সার্ভারে কোনো একটি রিকোয়েস্ট হ্যান্ডলার বাগ-এর
// কারণে panic করলে যেন পুরো সার্ভার বন্ধ না হয়ে কেবল ওই রিকোয়েস্টকে `500 Internal
// Server Error` দেওয়া যায় — সেজন্য recovery middleware ব্যবহৃত হয়!
//
// (খ) কীভাবে কাজ করে:
// - `recover()` **অবশ্যই** একটি `defer` করা ফাংশনের *সরাসরি* ভেতর থেকে কল করতে হবে!
// - `defer recover()` সরাসরি লিখলে বা nested helper-এ লিখলে তা `nil` রিটার্ন করবে।
// - Named return value ব্যবহার করে panic-কে একটি স্ট্যান্ডার্ড `error`-এ রূপান্তর
//   করা যায় (`err = fmt.Errorf("recovered: %v", r)`)।
//
// (গ) FAANG ইন্টারভিউ টিপস (খুবই গুরুত্বপূর্ণ!):
// - **Goroutine Panic Isolation:** একটি goroutine-এ panic হলে `main` goroutine-এর
//   `recover()` সেটি ধরতে পারে না! প্রতিটি নতুন `go func()`-এর ভেতর নিজস্ব
//   `defer recover()` না থাকলে পুরো প্রসেস ক্র্যাশ করবে।
// - `net/http` সার্ভার প্রতিটি request goroutine-এ স্বয়ংক্রিয়ভাবে panic recover করে,
//   কিন্তু নিজের তৈরি worker goroutine-এ আপনাকেই করতে হবে।
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/17_Recover.go
// ============================================================================

import "fmt"

// safeDivide ভাগ শূন্য হলে panic-কে নিরাপদ error-এ পরিণত করে
func safeDivide(a, b int) (result int, err error) {
	// Named return (result, err) ব্যবহার করায় defer থেকে `err` পরিবর্তন করা যাচ্ছে
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic থেকে উদ্ধার (recovered): %v", r)
		}
	}()

	if b == 0 {
		panic("শূন্য দিয়ে ভাগ করা হয়েছে (division by zero)")
	}
	return a / b, nil
}

func main() {
	if res, err := safeDivide(20, 4); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("20 / 4 =", res)
	}

	if res, err := safeDivide(10, 0); err != nil {
		fmt.Println("নিরাপদভাবে ধরা error:", err)
	} else {
		fmt.Println("Result:", res)
	}

	fmt.Println("সার্ভার এখনো সচল আছে!")
}
