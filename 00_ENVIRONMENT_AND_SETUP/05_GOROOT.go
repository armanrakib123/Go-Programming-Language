//go:build ignore

package main

// ============================================================================
// বিষয়: GOROOT কী এবং কীভাবে Standard Library লোড হয় (Understanding GOROOT)
// ============================================================================
// (ক) কী এবং কেন:
// `GOROOT` হলো সেই ডিরেক্টরি যেখানে Go SDK (কম্পাইলার, টুলচেইন এবং Standard
// Library যেমন `fmt`, `net/http`, `sync`) ইনস্টল করা থাকে। সাধারণত এটি user-কে
// ম্যানুয়ালি সেট করতে হয় না; `go` বাইনারি নিজেই তার অবস্থান চিনে নেয়।
//
// (খ) কীভাবে কাজ করে:
// এই প্রোগ্রামটি `runtime.GOROOT()` (দ্রষ্টব্য: Go 1.24+ এ এটি deprecated হলেও
// শেখার জন্য `go env GOROOT` বা `build.Default.GOROOT` এর সাথে তুলনা করে দেখা
// полезно) এবং `go/build`-এর মাধ্যমে Standard Library-এর প্রকৃত পথ যাচাই করে।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - `GOROOT` vs `GOPATH`:
//   `GOROOT` = Go নিজে কোথায় ইনস্টল আছে (Compiler + Standard Library)।
//   `GOPATH` = আপনার ডাউনলোড করা 3rd-party modules ও compiled binaries কোথায় থাকে।
// - কখনোই `GOROOT`-এর ভেতরে নিজের প্রজেক্টের কোড রাখবেন না!
//
// (ঘ) রান করার কমান্ড:
// go run 00_ENVIRONMENT_AND_SETUP/05_GOROOT.go
// ============================================================================

import (
	"fmt"
	"go/build"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	fmt.Println("=== GOROOT ও Standard Library ===")

	// ১. `go env GOROOT` দিয়ে প্রকৃত GOROOT বের করা (সর্বাধিক নির্ভরযোগ্য উপায়)
	out, err := exec.Command("go", "env", "GOROOT").Output()
	goroot := strings.TrimSpace(string(out))
	if err != nil || goroot == "" {
		goroot = build.Default.GOROOT
	}

	fmt.Printf("কার্যকর GOROOT      : %s\n", goroot)
	fmt.Printf("GOROOT Env Variable : %q (ফাঁকা থাকাটাই স্বাভাবিক)\n", os.Getenv("GOROOT"))

	// ২. GOROOT/src-এর ভেতরে Standard Library প্যাকেজ পরীক্ষা (যেমন fmt, net/http)
	stdSrc := filepath.Join(goroot, "src")
	fmt.Printf("Standard Lib Path   : %s\n", stdSrc)

	samplePkgs := []string{"fmt", "net/http", "sync", "runtime"}
	fmt.Println("\n--- Standard Library প্যাকেজ ভেরিফিকেশন ---")
	for _, pkg := range samplePkgs {
		pkgPath := filepath.Join(stdSrc, filepath.FromSlash(pkg))
		if info, err := os.Stat(pkgPath); err == nil && info.IsDir() {
			fmt.Printf("  [OK] %-10s -> %s\n", pkg, pkgPath)
		} else {
			fmt.Printf("  [NO] %-10s পাওয়া যায়নি\n", pkg)
		}
	}

	// ৩. আপনার কোড সরাসরি Standard Library-তে গিয়ে পড়তে পারেন!
	fmt.Println("\nপ্রো টিপ: Go-এর Standard Library নিজেই Go ভাষায় লেখা এবং অত্যন্ত পরিষ্কার।")
	fmt.Println("ইন্টারভিউ প্রস্তুতির জন্য `sync/mutex.go` বা `runtime/slice.go` পড়ে দেখতে পারেন!")
}
