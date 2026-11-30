//go:build ignore

package main

// ============================================================================
// বিষয়: Go প্রজেক্ট ডিরেক্টরি ও ওয়ার্কস্পেস স্ট্রাকচার (Go Workspace Layout)
// ============================================================================
// (ক) কী এবং কেন:
// একটি Go প্রজেক্ট কোথায় থাকবে এবং ফাইলগুলো কীভাবে সাজানো হবে তা Go 1.11-এর আগে
// `GOPATH/src`-এর ভেতর কঠোরভাবে বাঁধা ছিল। কিন্তু আধুনিক Go-তে (Go Modules)
// আপনি আপনার কম্পিউটারের যেকোনো ফোল্ডারে প্রজেক্ট তৈরি করতে পারেন।
//
// (খ) কীভাবে কাজ করে:
// এই প্রোগ্রামটি বর্তমান working directory স্ক্যান করে দেখে এখানে `go.mod` বা
// `go.work` আছে কি না, এবং Standard Go Project Layout (`cmd/`, `internal/`,
// `pkg/`) সম্পর্কে ধারণা দেয়।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - `internal/` ডিরেক্টরির বিশেষ অর্থ আছে: Go compiler নিশ্চিত করে যে `internal`
//   প্যাকেজ শুধু তার parent ডিরেক্টরির ভেতরের কোড থেকেই import করা যাবে, বাইরের
//   কোনো module থেকে নয়! এটি বড় সিস্টেমে encapsulation রক্ষা করে।
//
// (ঘ) রান করার কমান্ড:
// go run 00_ENVIRONMENT_AND_SETUP/03_Go_Workspace.go
// ============================================================================

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	fmt.Println("=== Go Project Directory & Layout ===")

	cwd, err := os.Getwd()
	if err != nil {
		fmt.Printf("Working directory পাওয়া যায়নি: %v\n", err)
		return
	}
	fmt.Printf("বর্তমান ডিরেক্টরি: %s\n", cwd)

	// বর্তমান বা উপরের ডিরেক্টরিতে `go.mod` খুঁজে বের করা
	modPath := findFileUpwards(cwd, "go.mod")
	if modPath != "" {
		fmt.Printf("Module Root পাওয়া গেছে: %s\n", filepath.Dir(modPath))
	} else {
		fmt.Println("কোনো `go.mod` ফাইল খুঁজে পাওয়া যায়নি।")
	}

	// `go.work` (Multi-module workspace) আছে কি না দেখা
	workPath := findFileUpwards(cwd, "go.work")
	if workPath != "" {
		fmt.Printf("Workspace File পাওয়া গেছে: %s\n", workPath)
	} else {
		fmt.Println("Multi-module `go.work` নেই (Single-module প্রজেক্ট)।")
	}

	// প্রোডাকশন-গ্রেড Go ফোল্ডার স্ট্রাকচার দেখানো
	fmt.Println("\n--- প্রোডাকশন Go প্রজেক্ট লেআউট ---")
	layout := []struct {
		dir  string
		desc string
	}{
		{"cmd/", "মূল অ্যাপ্লিকেশন এন্ট্রিপয়েন্ট (package main)"},
		{"internal/", "প্রাইভেট কোড যা বাইরের module import করতে পারবে না (compiler-enforced)"},
		{"pkg/", "পাবলিক লাইব্রেরি কোড (অন্য প্রজেক্ট ব্যবহার করতে পারে)"},
		{"api/", "OpenAPI/Swagger বা Protocol Buffers (.proto) ফাইল"},
		{"go.mod", "Module path, Go version ও dependency তালিকা"},
		{"go.sum", "Dependencies-এর cryptographic checksum (tamper protection)"},
	}
	for _, item := range layout {
		fmt.Printf("  %-12s -> %s\n", item.dir, item.desc)
	}
}

// findFileUpwards বর্তমান ডিরেক্টরি থেকে উপরের দিকে নির্দিষ্ট ফাইলটি খোঁজে
func findFileUpwards(startDir, target string) string {
	dir := startDir
	for {
		candidate := filepath.Join(dir, target)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			// রুট ডিরেক্টরিতে পৌঁছে গেছি
			return ""
		}
		dir = parent
	}
}
