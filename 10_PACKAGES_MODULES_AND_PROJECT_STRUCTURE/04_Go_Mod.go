//go:build ignore

package main

// ============================================================================
// বিষয়: `go.mod` ও Runtime BuildInfo পড়া (`runtime/debug.ReadBuildInfo`)
// ============================================================================
// (ক) কী এবং কেন:
// `go.mod` ফাইলটি আপনার প্রজেক্টের মডিউল পাথ, ন্যূনতম Go ভার্সন, এবং ডিপেন্ডেন্সি
// নির্ধারণ করে। প্রোডাকশনে `debug.ReadBuildInfo()` দিয়ে বাইনারির ভেতর থেকেই
// বিল্ড ভার্সন ও ডিপেন্ডেন্সি লিস্ট দেখা যায়!
//
// (গ) রান করার কমান্ড:
// go run 10_PACKAGES_MODULES_AND_PROJECT_STRUCTURE/04_Go_Mod.go
// ============================================================================

import (
	"fmt"
	"runtime/debug"
)

func main() {
	if info, ok := debug.ReadBuildInfo(); ok {
		fmt.Println("Go Version:", info.GoVersion)
		fmt.Println("Main Module:", info.Main.Path, "Version:", info.Main.Version)
	}
}
