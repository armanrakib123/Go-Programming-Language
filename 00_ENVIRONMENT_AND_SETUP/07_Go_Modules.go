//go:build ignore

package main

// ============================================================================
// বিষয়: Go Modules (`go.mod` ও `go.sum`) এবং Minimal Version Selection (MVS)
// ============================================================================
// (ক) কী এবং কেন:
// Go Modules হলো Go-এর অফিশিয়াল dependency management সিস্টেম। প্রতিটি module-এর
// রুটে একটি `go.mod` ফাইল থাকে যা module-এর নাম, Go ভার্সন, এবং নির্ভরশীল
// প্যাকেজগুলো ঘোষণা করে।
//
// (খ) কীভাবে কাজ করে:
// এই প্রোগ্রামটি বর্তমান প্রজেক্টের `go.mod` ফাইলটি খুঁজে পড়ে এবং গুরুত্বপূর্ণ
// `go mod` কমান্ড ও Minimal Version Selection (MVS) অ্যালগরিদম ব্যাখ্যা করে।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - অন্য ভাষায় (npm/pip) সাধারণত *newest* compatible version নেয়, কিন্তু Go
//   ব্যবহার করে **MVS (Minimal Version Selection)** — অর্থাৎ build-এ সবসময়
//   প্রয়োজনীয় *সর্বনিম্ন* সামঞ্জস্যপূর্ণ ভার্সন বেছে নেয়। এর ফলে builds 100%
//   reproducible ও predictable হয় (lockfile-এর ওপর কম নির্ভরশীলতা)!
// - `go.sum` কোনো lockfile নয়; এটি cryptographic hash database (security-র জন্য)।
//
// (ঘ) রান করার কমান্ড:
// go run 00_ENVIRONMENT_AND_SETUP/07_Go_Modules.go
// ============================================================================

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	fmt.Println("=== Go Modules (`go.mod` & `go.sum`) ===")

	cwd, err := os.Getwd()
	if err != nil {
		fmt.Printf("ত্রুটি: %v\n", err)
		return
	}

	modFile := filepath.Join(cwd, "go.mod")
	data, err := os.ReadFile(modFile)
	if err != nil {
		fmt.Printf("`go.mod` পড়া যায়নি (%s): %v\n", modFile, err)
		fmt.Println("নতুন module তৈরি করতে: `go mod init github.com/username/project`")
		return
	}

	fmt.Printf("পাওয়া `go.mod` (%s):\n", modFile)
	fmt.Println("----------------------------------------")
	fmt.Println(strings.TrimSpace(string(data)))
	fmt.Println("----------------------------------------")

	fmt.Println("\n--- অত্যাবশ্যকীয় `go mod` কমান্ডসমূহ ---")
	cmds := []struct {
		cmd  string
		desc string
	}{
		{"go mod init <module-path>", "নতুন `go.mod` ফাইল তৈরি করে"},
		{"go mod tidy", "অব্যবহৃত dependency সরায় ও প্রয়োজনীয়গুলো যোগ করে"},
		{"go get pkg@v1.2.3", "নির্দিষ্ট ভার্সনে dependency আপডেট বা যোগ করে"},
		{"go mod verify", "`go.sum`-এর সাথে local cache-এর hash মিলিয়ে দেখে"},
		{"go mod vendor", "অফলাইন/air-gapped বিল্ডের জন্য `vendor/` ফোল্ডারে কপি করে"},
		{"go list -m all", "প্রজেক্টের সব direct এবং transitive dependencies দেখায়"},
	}
	for _, c := range cmds {
		fmt.Printf("  %-28s : %s\n", c.cmd, c.desc)
	}
}
