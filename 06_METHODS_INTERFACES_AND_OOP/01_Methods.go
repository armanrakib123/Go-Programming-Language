//go:build ignore

// ============================================================================
// বিষয়: Go-তে মেথড (Methods on Structs & Custom Types)
// ============================================================================
// (a) কী এবং কেন:
//     Go-তে `class` নেই; তার বদলে কোনো নির্দিষ্ট টাইপের সাথে যুক্ত ফাংশনকে
//     **Method** বলে। এটি লেখার জন্য ফাংশনের নামের আগে একটি **Receiver** যুক্ত করা হয়।
//
// (b) Go-এর বিশেষত্ব:
//     শুধু `struct` নয়, আপনার নিজের প্যাকেজে ডিফাইন করা *যেকোনো* named type
//     (যেমন `type Celsius float64`, `type Status int`, `type HandlerFunc func()`)
//     এর ওপরও মেথড লেখা যায়! (তবে built-in বা অন্য প্যাকেজের টাইপে সরাসরি মেথড যোগ করা যায় না)।
//
// (c) FAANG ইন্টারভিউ টিপস:
//     - Method মূলত এমন একটি ফাংশন যার প্রথম আর্গুমেন্ট হলো receiver!
//       অর্থাৎ `r.Area()` হলো `Rectangle.Area(r)`-এর syntactic sugar।
//     - Method Expression (`Rectangle.Area`) এবং Method Value (`r.Area`) ফাংশন হিসেবে পাস করা যায়।
//
// রান করার কমান্ড: go run 06_METHODS_INTERFACES_AND_OOP/01_Methods.go
// ============================================================================

package main

import (
	"fmt"
	"math"
)

// ১. Struct-এর ওপর মেথড
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// ২. Non-struct named type-এর ওপর মেথড
type Celsius float64

func (c Celsius) ToFahrenheit() float64 {
	return float64(c)*9.0/5.0 + 32.0
}

// ৩. Function type-এর ওপর মেথড (যেমন stdlib-এর `http.HandlerFunc` ঠিক এই প্যাটার্ন ব্যবহার করে!)
type Validator func(string) bool

func (v Validator) ValidateAll(items []string) bool {
	for _, item := range items {
		if !v(item) {
			return false
		}
	}
	return true
}

func main() {
	c := Circle{Radius: 5}
	fmt.Printf("বৃত্তের ক্ষেত্রফল: %.2f\n", c.Area())

	// Method Value ও Method Expression ডেমো
	areaFn := c.Area          // Method Value: c-কে ক্যাপচার করেছে
	areaExpr := Circle.Area   // Method Expression: প্রথম আর্গুমেন্ট হিসেবে Circle নেয়
	fmt.Printf("Method Value: %.2f | Method Expression: %.2f\n", areaFn(), areaExpr(c))

	temp := Celsius(37.0)
	fmt.Printf("৩৭°C = %.1f°F\n", temp.ToFahrenheit())

	nonEmpty := Validator(func(s string) bool { return len(s) > 0 })
	fmt.Println("সবগুলো অ-খালি?:", nonEmpty.ValidateAll([]string{"go", "rust"}))
}
