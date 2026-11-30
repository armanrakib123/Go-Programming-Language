//go:build ignore

package main

// ============================================================================
// বিষয়: Go ইনস্টলেশন এবং সিস্টেম ভেরিফিকেশন (Install Go & Verify Runtime)
// ============================================================================
// (ক) কী এবং কেন:
// Go (বা Golang) হলো Google-এর তৈরি একটি statically typed, compiled ভাষা যা
// দ্রুত কম্পাইলেশন, সহজ concurrency (`goroutine`, `channel`) এবং চমৎকার
// performance-এর জন্য FAANG ও cloud-native (Docker, Kubernetes, Terraform)
// ইকোসিস্টেমে ব্যাপকভাবে ব্যবহৃত হয়।
//
// (খ) কীভাবে কাজ করে:
// এই প্রোগ্রামটি `runtime` এবং `os` প্যাকেজ ব্যবহার করে যাচাই করে আপনার মেশিনে
// Go সঠিকভাবে ইনস্টল আছে কি না, কোন OS ও CPU architecture-এ চলছে এবং কয়টি
// logical CPU ব্যবহার করতে পারবে।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// ইন্টারভিউতে প্রায়ই জিজ্ঞেস করা হয়: "Go কীভাবে cross-platform binary বানায়?"
// উত্তর: Go কোনো VM (যেমন JVM) ছাড়াই সরাসরি machine code কম্পাইল করে, এবং
// `GOOS` ও `GOARCH` পরিবর্তন করে যেকোনো প্ল্যাটফর্মের binary তৈরি করা যায়।
//
// (ঘ) রান করার কমান্ড:
// go run 00_ENVIRONMENT_AND_SETUP/01_Install_Go.go
// ============================================================================

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func main() {
	fmt.Println("=== Go ইনস্টলেশন ও সিস্টেম ভেরিফিকেশন ===")

	// ১. বর্তমান সিস্টেমের Go ভার্সন ও প্ল্যাটফর্ম তথ্য
	fmt.Printf("Go ভার্সন       : %s\n", runtime.Version())
	fmt.Printf("অপারেটিং সিস্টেম : %s (GOOS)\n", runtime.GOOS)
	fmt.Printf("আর্কিটেকচার     : %s (GOARCH)\n", runtime.GOARCH)
	fmt.Printf("কম্পাইলার       : %s\n", runtime.Compiler)
	fmt.Printf("Logical CPUs    : %d\n", runtime.NumCPU())

	// ২. বর্তমান executable এবং working directory দেখা
	cwd, err := os.Getwd()
	if err == nil {
		fmt.Printf("Working Dir     : %s\n", cwd)
	}

	// ৩. PATH থেকে `go` বাইনারি খুঁজে পাওয়া যাচ্ছে কি না তা পরীক্ষা
	goPath, err := exec.LookPath("go")
	if err != nil {
		fmt.Println("সতর্কতা: PATH-এ `go` কমান্ড পাওয়া যায়নি।")
	} else {
		fmt.Printf("Go Binary Path  : %s\n", goPath)
	}

	// ৪. `go version` কমান্ড চালিয়ে আউটপুট দেখা
	out, err := exec.Command("go", "version").CombinedOutput()
	if err != nil {
		fmt.Printf("`go version` চালাতে সমস্যা হয়েছে: %v\n", err)
		return
	}
	fmt.Printf("CLI Output      : %s\n", strings.TrimSpace(string(out)))

	// ৫. ইনস্টলেশন নির্দেশিকা সারাংশ
	fmt.Println("\n--- ইনস্টলেশন চেকলিস্ট ---")
	fmt.Println("১. অফিসিয়াল ওয়েবসাইট (https://go.dev/dl/) থেকে installer ডাউনলোড করুন।")
	fmt.Println("২. `go version` দিয়ে ভার্সন নিশ্চিত করুন।")
	fmt.Println("৩. IDE হিসেবে VS Code (Go extension) বা GoLand ব্যবহার করুন।")
}
