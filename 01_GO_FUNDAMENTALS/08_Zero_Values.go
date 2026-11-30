//go:build ignore

package main

// ============================================================================
// বিষয়: জিরো ভ্যালু দর্শন (Zero Values — "Make the Zero Value Useful")
// ============================================================================
// (ক) কী এবং কেন:
// C বা C++-এ ভেরিয়েবল ইনিশিয়ালাইজ না করলে garbage value থাকে যা ভয়ংকর নিরাপত্তা
// ত্রুটি ঘটায়। Go-তে কোনো uninitialized ভেরিয়েবল থাকে না! প্রতিটি ভেরিয়েবল
// ডিক্লেয়ার করার সাথে সাথেই তার টাইপ অনুযায়ী একটি deterministic **Zero Value** পায়।
//
// (খ) কীভাবে কাজ করে:
//   - Numeric (`int`, `float64`) -> `0`
//   - `bool`                     -> `false`
//   - `string`                   -> `""` (খালি স্ট্রিং)
//   - Pointer, Slice, Map, Chan, Func, Interface -> `nil`
//
// (গ) FAANG ইন্টারভিউ টিপস (অত্যন্ত গুরুত্বপূর্ণ!):
// - **Slice vs Map Zero Value:**
//   - `var s []int` (nil slice): এর ওপর `append(s, 1)` এবং `len(s)` নিরাপদে কাজ করে!
//   - `var m map[string]int` (nil map): এর থেকে পড়া (`m["a"]`) নিরাপদ (0 দেয়), কিন্তু
//     এতে **write (`m["a"] = 1`) করলে runtime PANIC** হবে! অবশ্যই `make` দিয়ে তৈরি করতে হবে।
// - Go প্রবাদ: *"Make the zero value useful"* — যেমন `sync.Mutex` বা `bytes.Buffer`
//   কোনো constructor ছাড়াই ডিক্লেয়ার করেই সরাসরি ব্যবহার করা যায়!
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/08_Zero_Values.go
// ============================================================================

import (
	"bytes"
	"fmt"
)

func main() {
	var i int
	var f float64
	var b bool
	var s string
	var p *int
	var sl []int
	var m map[string]int

	fmt.Println("=== Go Zero Values ===")
	fmt.Printf("int     : %d\n", i)
	fmt.Printf("float64 : %f\n", f)
	fmt.Printf("bool    : %v\n", b)
	fmt.Printf("string  : %q\n", s)
	fmt.Printf("*int    : %v\n", p)
	fmt.Printf("[]int   : %v (is nil? %v, len=%d)\n", sl, sl == nil, len(sl))
	fmt.Printf("map     : %v (is nil? %v)\n", m, m == nil)

	// Useful Zero Value উদাহরণ ১: nil slice-এ append করা নিরাপদ
	sl = append(sl, 10, 20)
	fmt.Println("nil slice-এ append করার পর:", sl)

	// Useful Zero Value উদাহরণ ২: bytes.Buffer কোনো constructor ছাড়াই কাজ করে
	var buf bytes.Buffer
	buf.WriteString("Zero value buffer কাজ করছে!")
	fmt.Println(buf.String())
}
