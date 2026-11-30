//go:build ignore

package main

// ============================================================================
// বিষয়: Go ভার্সন এবং Build Info বিশ্লেষণ (Go Version & Build Metadata)
// ============================================================================
// (ক) কী এবং কেন:
// প্রোডাকশন সিস্টেমে (যেমন Google বা Uber-এর microservices) শুধু `go version`
// জানলেই হয় না, একটি compiled binary কোন Go ভার্সন, কোন module path,
// এবং কোন VCS (Git commit) থেকে তৈরি হয়েছে তা runtime-এ জানা জরুরি।
//
// (খ) কীভাবে কাজ করে:
// `runtime.Version()` দেয় Go SDK-এর ভার্সন। আর `runtime/debug.ReadBuildInfo()`
// compiled binary-এর ভেতরে embedded থাকা module, Go version এবং build settings
// বের করে আনে (এটি Go 1.18+ এ অত্যন্ত শক্তিশালী)।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - `go.mod`-এ `go 1.26` থাকলে `toolchain` এবং `forward compatibility` (Go 1.21+)
//   স্বয়ংক্রিয়ভাবে পুরনো কোডের behaviour বজায় রাখে।
// - Go 1.22-এ `for` loop variable capture semantics বদলেছে — তাই ভার্সন জানা crucial!
//
// (ঘ) রান করার কমান্ড:
// go run 00_ENVIRONMENT_AND_SETUP/02_Go_Version.go
// ============================================================================

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

func main() {
	fmt.Println("=== Go Version & Build Info ===")

	// ১. Runtime Go Version এবং MaxProcs
	fmt.Printf("Runtime Go Version : %s\n", runtime.Version())
	// runtime.GOMAXPROCS(0) দিলে কোনো পরিবর্তন ছাড়াই বর্তমান মান রিটার্ন করে
	fmt.Printf("Current GOMAXPROCS : %d\n", runtime.GOMAXPROCS(0))

	// ২. Binary-তে embed হওয়া BuildInfo পড়া
	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("BuildInfo পাওয়া যায়নি (সম্ভবত module মোড ছাড়া বিল্ড করা হয়েছে)।")
		return
	}

	fmt.Printf("Build Go Version   : %s\n", info.GoVersion)
	fmt.Printf("Main Package Path  : %s\n", info.Path)
	fmt.Printf("Main Module Path   : %s\n", info.Main.Path)
	fmt.Printf("Main Module Ver    : %s\n", info.Main.Version)

	// ৩. প্রথম কয়েকটি Build Settings প্রিন্ট করা (যেমন -compiler, CGO_ENABLED, vcs)
	fmt.Println("\n--- গুরুত্বপূর্ণ Build Settings ---")
	interesting := map[string]bool{
		"-compiler":   true,
		"CGO_ENABLED": true,
		"GOARCH":      true,
		"GOOS":        true,
		"vcs":         true,
		"vcs.revision": true,
	}

	count := 0
	for _, s := range info.Settings {
		if interesting[s.Key] {
			fmt.Printf("  %-14s = %s\n", s.Key, s.Value)
			count++
		}
	}
	if count == 0 {
		fmt.Println("  (কোনো ম্যাচিং build setting পাওয়া যায়নি)")
	}
}
