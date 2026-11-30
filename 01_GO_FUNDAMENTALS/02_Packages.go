//go:build ignore

package main

// ============================================================================
// বিষয়: Go প্যাকেজ এবং Visibility Rules (Packages & Exported Identifiers)
// ============================================================================
// (ক) কী এবং কেন:
// Go-তে কোড সংগঠিত করার মৌলিক একক হলো `package`। একই ফোল্ডারের সব `.go` ফাইলের
// প্যাকেজ নাম সাধারণত একই হতে হয়। অন্য প্যাকেজ থেকে কোনো ফাংশন, ভেরিয়েবল বা
// struct ব্যবহার করা যাবে কি না তা নির্ধারিত হয় নামের প্রথম অক্ষর দিয়ে!
//
// (খ) কীভাবে কাজ করে:
// - Capital letter দিয়ে শুরু (যেমন `Println`, `MaxRetry`, `User`): **Exported (Public)** —
//   বাইরের প্যাকেজ থেকে অ্যাক্সেস করা যায়।
// - Small letter দিয়ে শুরু (যেমন `helper`, `maxRetry`, `config`): **Unexported (Private)** —
//   শুধু একই প্যাকেজের ভেতরেই ব্যবহার করা যায়।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - Go-তে `public`, `private`, `protected` কীওয়ার্ড নেই। Visibility হলো package-level!
// - `init()` ফাংশন: একই প্যাকেজে একাধিক `init()` থাকতে পারে; একটি ফাইলের `init()`
//   lexical order-এ ও imported প্যাকেজের `init()` আগে চলে। তবে প্রোডাকশন কোডে
//   অতিরিক্ত `init()` এড়িয়ে চলা ভালো কারণ এটি টেস্টিং ও dependency tracking কঠিন করে।
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/02_Packages.go
// ============================================================================

import (
	"fmt"
	"math"
)

// Exported constant (বড় হাতের অক্ষর দিয়ে শুরু -> অন্য প্যাকেজ থেকে দৃশ্যমান)
const AppName = "FAANG-Go-Service"

// unexported constant (ছোট হাতের অক্ষর -> শুধু এই প্যাকেজের ভেতর সীমাবদ্ধ)
const internalSecret = "pkg-only-key"

// ExportedFunction বাইরের প্যাকেজ থেকে কল করা যেত (যদি এটি `main` না হয়ে library হতো)
func ExportedFunction(radius float64) float64 {
	return calculateCircleArea(radius)
}

// unexported helper ফাংশন (internal encapsulation)
func calculateCircleArea(r float64) float64 {
	// math.Pi ও math.Pow — দুটোই `math` প্যাকেজের exported identifier!
	return math.Pi * math.Pow(r, 2)
}

func main() {
	fmt.Printf("অ্যাপের নাম (Exported): %s\n", AppName)
	fmt.Printf("ইন্টারনাল কী (Unexported): %s\n", internalSecret)
	fmt.Printf("ব্যাসার্ধ 5-এর বৃত্তের ক্ষেত্রফল: %.2f\n", ExportedFunction(5))
}
