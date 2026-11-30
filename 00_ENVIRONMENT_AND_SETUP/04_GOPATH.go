//go:build ignore

package main

// ============================================================================
// বিষয়: GOPATH কী এবং আধুনিক Go-তে এর ভূমিকা (Understanding GOPATH)
// ============================================================================
// (ক) কী এবং কেন:
// `GOPATH` ছিল Go-এর পুরনো workspace মডেল (Go 1.11-এর আগে), যেখানে সব প্রজেক্ট
// এবং ডাউনলোড করা প্যাকেজ `$GOPATH/src`-এ রাখতে হতো। আধুনিক Go-তে কোড যেকোনো
// জায়গায় রাখা যায়, কিন্তু `GOPATH` এখনো অত্যন্ত গুরুত্বপূর্ণ কারণ:
//   - `$GOPATH/pkg/mod` -> ডাউনলোড করা module cache থাকে।
//   - `$GOPATH/bin`     -> `go install` দিয়ে ইনস্টল করা binary টুলস থাকে।
//
// (খ) কীভাবে কাজ করে:
// এই প্রোগ্রামটি `go/build` এবং `os` প্যাকেজ ব্যবহার করে ডিফল্ট/কাস্টম `GOPATH`,
// `GOMODCACHE`, এবং `GOBIN` লোকেশনগুলো দেখায়।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - CI/CD পাইপলাইনে (যেমন GitHub Actions বা Bazel) build দ্রুত করার জন্য
//   `$GOPATH/pkg/mod` (অর্থাৎ `GOMODCACHE`) cache করা হয় যাতে প্রতিবার ইন্টারনেট
//   থেকে dependency ডাউনলোড করতে না হয়।
//
// (ঘ) রান করার কমান্ড:
// go run 00_ENVIRONMENT_AND_SETUP/04_GOPATH.go
// ============================================================================

import (
	"fmt"
	"go/build"
	"os"
	"path/filepath"
)

func main() {
	fmt.Println("=== GOPATH এবং এর আধুনিক ব্যবহার ===")

	// ১. Environment variable বনাম Default GOPATH
	envGopath := os.Getenv("GOPATH")
	effectiveGopath := build.Default.GOPATH

	if envGopath == "" {
		fmt.Printf("GOPATH env সেট করা নেই; Go ডিফল্ট ব্যবহার করছে: %s\n", effectiveGopath)
	} else {
		fmt.Printf("GOPATH env সেট করা আছে: %s\n", envGopath)
	}

	// ২. GOPATH-এর ভেতরের তিনটি প্রধান সাব-ডিরেক্টরি
	// Note: Windows/Unix উভয় ক্ষেত্রেই filepath.Join সঠিক separator ব্যবহার করে
	subDirs := []struct {
		name string
		path string
		role string
	}{
		{"bin", filepath.Join(effectiveGopath, "bin"), "`go install` দিয়ে তৈরি compiled binaries"},
		{"pkg/mod", filepath.Join(effectiveGopath, "pkg", "mod"), "Go Modules-এর গ্লোবাল cache (GOMODCACHE)"},
		{"src", filepath.Join(effectiveGopath, "src"), "লিগ্যাসি GOPATH মোডের সোর্স কোড (বর্তমানে ঐচ্ছিক)"},
	}

	fmt.Println("\n--- GOPATH ডিরেক্টরি স্ট্রাকচার ---")
	for _, d := range subDirs {
		exists := "অবস্থান নেই (প্রয়োজনে তৈরি হবে)"
		if _, err := os.Stat(d.path); err == nil {
			exists = "বিদ্যমান আছে"
		}
		fmt.Printf("  %-8s: %s\n", d.name, d.path)
		fmt.Printf("           কাজ: %s [%s]\n", d.role, exists)
	}

	// ৩. GOBIN পরীক্ষা
	gobin := os.Getenv("GOBIN")
	if gobin == "" {
		gobin = filepath.Join(effectiveGopath, "bin")
	}
	fmt.Printf("\nকার্যকর GOBIN: %s\n", gobin)
	fmt.Println("টিপ: `go install` করা টুলস টার্মিনাল থেকে চালাতে GOBIN আপনার সিস্টেম PATH-এ রাখুন।")
}
