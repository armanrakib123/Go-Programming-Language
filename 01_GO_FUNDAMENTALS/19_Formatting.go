//go:build ignore

package main

// ============================================================================
// বিষয়: স্ট্রিং ফরম্যাটিং (`fmt` Verbs & Custom `Stringer`)
// ============================================================================
// (ক) কী এবং কেন:
// ডিবাগিং, লগিং এবং এরর মেসেজ তৈরিতে `fmt`-এর format verbs জানা অত্যন্ত জরুরি।
// Python-এর f-string-এর মতো না হলেও Go-এর `%v`, `%+v`, `%#v`, `%T`, `%q`
// ডিবাগিংকে অবিশ্বাস্যভাবে সহজ করে তোলে।
//
// (খ) কীভাবে কাজ করে:
// - `%v`  -> যেকোনো ভ্যালুর ডিফল্ট ফরম্যাট
// - `%+v` -> struct-এর ফিল্ডের নামসহ মান দেখায় (ডিবাগিংয়ে খুব কাজে লাগে!)
// - `%#v` -> সম্পূর্ণ Go syntax আকারে দেখায় (টাইপসহ)
// - `%T`  -> ভ্যালুর Go টাইপ দেখায়
// - `%q`  -> কোটেশনসহ স্ট্রিং/rune দেখায় (অদৃশ্য স্পেস বা `\n` ধরতে দারুণ)
// - `%w`  -> শুধু `fmt.Errorf`-এ ব্যবহৃত হয় error wrap করার জন্য!
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - `fmt.Stringer` ইন্টারফেস (`String() string` মেথড) ইমপ্লিমেন্ট করলে আপনার
//   struct বা enum প্রিন্ট করার সময় সুন্দর মানব-পাঠযোগ্য আউটপুট দেয়। তবে
//   লক্ষ্য রাখবেন `String()` মেথডের ভেতরে `fmt.Sprintf("%v", s)` লিখলে
//   **infinite recursion** হয়ে stack overflow ক্র্যাশ হবে!
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/19_Formatting.go
// ============================================================================

import "fmt"

type ServerConfig struct {
	Host string
	Port int
	TLS  bool
}

func main() {
	cfg := ServerConfig{Host: "api.example.com", Port: 8443, TLS: true}

	fmt.Println("=== Struct ও Value ফরম্যাটিং ===")
	fmt.Printf("%%v  : %v\n", cfg)
	fmt.Printf("%%+v : %+v\n", cfg)
	fmt.Printf("%%#v : %#v\n", cfg)
	fmt.Printf("%%T  : %T\n", cfg)

	fmt.Println("\n=== সংখ্যা ও স্ট্রিং ফরম্যাটিং ===")
	n := 255
	fmt.Printf("Decimal: %d | Binary: %08b | Hex: %#x\n", n, n, n)

	latency := 12.34567
	fmt.Printf("Float (2 decimals): %.2f | Width 8: [%8.2f]\n", latency, latency)

	raw := "hello\tworld\n"
	fmt.Printf("%%s vs %%q -> %q\n", raw)

	// Sprintf দিয়ে নতুন ফরম্যাটেড স্ট্রিং তৈরি
	endpoint := fmt.Sprintf("https://%s:%d", cfg.Host, cfg.Port)
	fmt.Println("Endpoint:", endpoint)
}
