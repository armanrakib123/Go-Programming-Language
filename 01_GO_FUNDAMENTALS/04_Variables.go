//go:build ignore

package main

// ============================================================================
// বিষয়: ভেরিয়েবল ডিক্লারেশন ও স্কোপ (Variables & Scoping)
// ============================================================================
// (ক) কী এবং কেন:
// Go-তে ভেরিয়েবল ডিক্লেয়ার করার প্রধানত দুটি উপায় আছে:
//   ১. `var` কীওয়ার্ড — ফাংশনের ভেতরে বা বাইরে (package-level) ব্যবহার করা যায়।
//   ২. Short variable declaration (`:=`) — কেবল ফাংশনের ভেতরে ব্যবহার করা যায়।
//
// (খ) কীভাবে কাজ করে:
// `:=` বাম পাশে অন্তত একটি *নতুন* ভেরিয়েবল থাকলে আগে থেকে থাকা ভেরিয়েবলের
// মানও নতুন করে অ্যাসাইন করতে পারে। তবে ভিন্ন স্কোপে একই নামে `:=` ব্যবহার
// করলে **Variable Shadowing** হতে পারে — যা একটি ক্লাসিক বাগের উৎস!
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - **Variable Shadowing (খুবই কমন বাগ):**
//   `err` বা `x` বাইরের ব্লকে ছিল, ভেতরের `if` ব্লকে `x, err := foo()` লিখলে
//   ভেতরে নতুন `x` তৈরি হয়, বাইরের `x` আপডেট হয় না! `go vet -shadow` (বা
//   `golang.org/x/tools/go/analysis/passes/shadow`) দিয়ে এটি ধরা যায়।
// - অব্যবহৃত লোকাল ভেরিয়েবলও Go-তে compile error দেয়!
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/04_Variables.go
// ============================================================================

import "fmt"

// Package-level ভেরিয়েবল (`:=` এখানে ব্যবহার করা যায় না)
var globalServiceName = "AuthService"

// একাধিক var একসাথে ব্লক আকারে ঘোষণা (পরিষ্কার ও idiomatic)
var (
	maxConnections int     = 100
	timeoutSeconds float64 = 2.5
	isProduction   bool    = false
)

func main() {
	// ১. `var` দিয়ে ডিক্লারেশন ও ইনিশিয়ালাইজেশন
	var userCount int = 42
	var city string // মান না দিলে Zero value (`""`) পাবে
	city = "Dhaka"

	// ২. Short declaration (`:=`) — টাইপ স্বয়ংক্রিয়ভাবে অনুমান (infer) করে
	latencyMs := 12.4
	ok := true

	// ৩. এক লাইনে একাধিক ভেরিয়েবল
	host, port := "localhost", 8080

	fmt.Printf("Service: %s, Users: %d, City: %s\n", globalServiceName, userCount, city)
	fmt.Printf("Latency: %.1f ms, OK: %v, Endpoint: %s:%d\n", latencyMs, ok, host, port)
	fmt.Printf("Config -> MaxConn: %d, Timeout: %.1fs, Prod: %v\n",
		maxConnections, timeoutSeconds, isProduction)

	// ৪. Variable Shadowing উদাহরণ (সাবধান থাকবেন!)
	status := "initialized"
	if ok {
		// এখানে `:=` বাইরের `status`-কে পরিবর্তন না করে নতুন local `status` তৈরি করছে
		status := "shadowed-inside-if"
		fmt.Println("If ব্লকের ভেতরের status:", status)
	}
	// বাইরের `status` আগের মতোই আছে!
	fmt.Println("If ব্লকের বাইরের status:", status)
}
