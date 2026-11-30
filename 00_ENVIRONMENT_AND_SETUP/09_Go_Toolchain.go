//go:build ignore

package main

// ============================================================================
// বিষয়: Go Toolchain কমান্ডসমূহ (`go build`, `test`, `vet`, `fmt`, `doc`)
// ============================================================================
// (ক) কী এবং কেন:
// Go জনপ্রিয় হওয়ার বড় কারণ হলো এর "batteries-included" toolchain। C++ বা JS-এর
// মতো আলাদা formatter, linter, test runner বা package manager খুঁজতে হয় না;
// সবই `go` কমান্ডের ভেতর বিল্ট-ইন থাকে।
//
// (খ) কীভাবে কাজ করে:
// এই প্রোগ্রামটি প্রধান `go` CLI সাব-কমান্ডগুলো তালিকাভুক্ত করে এবং `go doc fmt.Println`
// চালিয়ে দেখায় কীভাবে টার্মিনাল থেকেই যেকোনো প্যাকেজের ডকুমেন্টেশন পড়া যায়।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - `go test -race ./...`: ডেটা রেস (data race) ধরার জন্য Go-এর সেরা অস্ত্র!
//   FAANG-এর CI পাইপলাইনে `-race` ছাড়া কোনো concurrent কোড merge হয় না।
// - `go vet ./...`: Compile হওয়া কোডের ভেতরের subtle bugs (যেমন `Printf`
//   format mismatch বা mutex copy) ধরে ফেলে।
// - `go build -gcflags="-m"`: Escape analysis দেখতে (কোন ভেরিয়েবল Stack-এ
//   যাচ্ছে আর কোনটা Heap-এ)।
//
// (ঘ) রান করার কমান্ড:
// go run 00_ENVIRONMENT_AND_SETUP/09_Go_Toolchain.go
// ============================================================================

import (
	"fmt"
	"os/exec"
	"strings"
)

func main() {
	fmt.Println("=== Go Toolchain মাস্টার গাইড ===")

	tools := []struct {
		cmd  string
		desc string
	}{
		{"go run main.go", "কম্পাইল করে সরাসরি প্রোগ্রাম চালায় (দ্রুত টেস্টিং)"},
		{"go build ./...", "প্রজেক্টের সব প্যাকেজ কম্পাইল করে binary তৈরি করে"},
		{"go test -v -race ./...", "ইউনিট টেস্ট + Data Race Detector চালায়"},
		{"go test -bench=. -benchmem", "Benchmark এবং memory allocation মাপে"},
		{"go vet ./...", "Static analysis করে সম্ভাব্য বাগ ধরে"},
		{"gofmt -w .", "Go-এর অফিশিয়াল স্টাইল অনুযায়ী কোড ফরম্যাট করে"},
		{"go doc <pkg>.<Symbol>", "ইন্টারনেট ছাড়াই টার্মিনালে ডকুমেন্টেশন দেখায়"},
		{"go tool pprof", "CPU এবং Memory profiling বিশ্লেষণ করে"},
	}

	for _, t := range tools {
		fmt.Printf("  %-28s -> %s\n", t.cmd, t.desc)
	}

	// লাইভ উদাহরণ: `go doc fmt.Println` চালানো
	fmt.Println("\n--- `go doc fmt.Println` এর আউটপুট ---")
	out, err := exec.Command("go", "doc", "fmt.Println").Output()
	if err != nil {
		fmt.Printf("go doc চালাতে সমস্যা: %v\n", err)
		return
	}
	fmt.Println(strings.TrimSpace(string(out)))
}
