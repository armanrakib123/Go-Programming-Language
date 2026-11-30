//go:build ignore

package main

// ============================================================================
// বিষয়: Maps (Hash Table ভিত্তিক Key-Value ডেটা স্ট্রাকচার)
// ============================================================================
// (ক) কী এবং কেন:
// Go-তে `map[K]V` হলো বিল্ট-ইন হ্যাশ ম্যাপ (O(1) average lookup/insert/delete)।
//
// (খ) FAANG ইন্টারভিউ টিপস:
// - `var m map[string]int` হলো **nil map** — পড়া যায় (zero value দেয়), কিন্তু
//   লেখার চেষ্টা করলে **panic: assignment to entry in nil map** হয়!
// - লেখার আগে অবশ্যই `make(map[K]V)` বা literal `map[K]V{}` দিয়ে তৈরি করতে হবে।
// - Map concurrent-safe নয়! একাধিক goroutine-এ একসাথে পড়লে-লিখলে `fatal error: concurrent map read and map write` হয়।
//
// (গ) রান করার কমান্ড:
// go run 04_MAPS_AND_STRUCTS/01_Maps.go
// ============================================================================

import "fmt"

func main() {
	var nilMap map[string]int
	fmt.Println("nilMap থেকে পড়া নিরাপদ:", nilMap["x"], "nil?", nilMap == nil)

	scores := make(map[string]int, 4) // preallocate capacity hint
	scores["Google"] = 100
	scores["Meta"] = 95
	fmt.Println("scores:", scores)
}
