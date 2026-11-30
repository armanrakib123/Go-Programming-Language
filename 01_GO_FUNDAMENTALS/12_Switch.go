//go:build ignore

package main

// ============================================================================
// বিষয়: Switch স্টেটমেন্ট (Switch, Expressionless Switch & Fallthrough)
// ============================================================================
// (ক) কী এবং কেন:
// অনেকগুলো `if-else if` লেখার চেয়ে `switch` অনেক পরিষ্কার ও পাঠযোগ্য। C/Java-র
// চেয়ে Go-এর `switch` অনেক বেশি নিরাপদ ও শক্তিশালী কারণ:
//   - প্রতিটি `case`-এর শেষে স্বয়ংক্রিয়ভাবে `break` হয় (ভুল করে fall-through হয় না!)
//   - এক `case`-এ কমা দিয়ে একাধিক মান দেওয়া যায় (`case "Sat", "Sun":`)
//   - শর্তবিহীন `switch` (`switch { ... }`) `if-else` চেইনের পরিষ্কার বিকল্প
//
// (খ) কীভাবে কাজ করে:
// যদি কখনো ইচ্ছাকৃতভাবে পরের `case`-এ যেতে চান, তবে `fallthrough` কীওয়ার্ড লিখতে
// হয়। আর কোনো ভেরিয়েবলের ডায়নামিক টাইপ (interface) পরীক্ষা করতে `Type Switch`
// ব্যবহৃত হয়।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - `fallthrough` পরের `case`-এর শর্ত চেক না করেই সোজা বডিতে ঢুকে পড়ে — তাই
//   খুব কম ও সাবধানে ব্যবহার করবেন।
// - Switch-এর ভেতরে `break` দিলে শুধু `switch` থেকে বের হয়; বাইরের `for` লুপ
//   ভাঙতে চাইলে লুপে লেবেল (`loop:`) দিয়ে `break loop` লিখতে হয়!
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/12_Switch.go
// ============================================================================

import (
	"fmt"
	"time"
)

func inspectType(v any) {
	// Type Switch: interface / any-এর আসল টাইপ বের করার idiomatic উপায়
	switch val := v.(type) {
	case int:
		fmt.Printf("এটি একটি পূর্ণসংখ্যা: %d\n", val)
	case string:
		fmt.Printf("এটি একটি স্ট্রিং (দৈর্ঘ্য %d): %q\n", len(val), val)
	case bool:
		fmt.Printf("এটি একটি বুলিয়ান: %v\n", val)
	default:
		fmt.Printf("অজানা টাইপ: %T\n", val)
	}
}

func main() {
	// ১. এক case-এ একাধিক মান
	day := time.Friday
	switch day {
	case time.Friday, time.Saturday:
		fmt.Println("সপ্তাহান্তে বিশ্রাম ও সিস্টেম ডিজাইন পড়া!")
	default:
		fmt.Println("কর্মদিবস: প্রোডাকশন কোড শিপিং।")
	}

	// ২. Tagless / Expressionless Switch (লম্বা if-else চেইনের বদলে)
	latencyMs := 180
	switch {
	case latencyMs < 50:
		fmt.Println("SLA: Excellent (Green)")
	case latencyMs < 200:
		fmt.Println("SLA: Acceptable (Yellow)")
	default:
		fmt.Println("SLA: Alert! High Latency (Red)")
	}

	// ৩. Type Switch উদাহরণ
	inspectType(42)
	inspectType("বাংলা Go")
	inspectType(3.14)
}
