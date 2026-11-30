//go:build ignore

package main

// ============================================================================
// বিষয়: Go Environment Variables (`go env`) এবং Cross-Compilation
// ============================================================================
// (ক) কী এবং কেন:
// Go toolchain-এর আচরণ নিয়ন্ত্রিত হয় অসংখ্য environment variable দ্বারা — যেমন
// `GOPROXY`, `GONOSUMDB`, `CGO_ENABLED`, `GOOS`, `GOARCH`, `GOMODCACHE`।
// বড় কোম্পানিতে (Google/FAANG) private Go modules, corporate proxy, এবং
// Linux container-এর জন্য Windows/Mac থেকে binary বানাতে এগুলো জানা অপরিহার্য।
//
// (খ) কীভাবে কাজ করে:
// এই প্রোগ্রামটি `go env -json` কমান্ড চালিয়ে JSON হিসেবে Go environment
// ভেরিয়েবলগুলো পড়ে এবং গুরুত্বপূর্ণগুলোর মানে ব্যাখ্যা করে।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - Docker image (যেমন `FROM scratch` বা `distroless`) খুব ছোট (< 10MB) করতে
//   চাইলে `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w"` ব্যবহার করা হয়!
// - `CGO_ENABLED=0` কেন? যাতে binary-টি সিস্টেমের `libc` (glibc/musl)-এর ওপর
//   নির্ভর না করে পুরোপুরি static binary হয়।
//
// (ঘ) রান করার কমান্ড:
// go run 00_ENVIRONMENT_AND_SETUP/06_Go_Environment.go
// ============================================================================

import (
	"encoding/json"
	"fmt"
	"os/exec"
)

func main() {
	fmt.Println("=== Go Environment Variables (`go env`) ===")

	// `go env -json` সব environment variable JSON ফরম্যাটে দেয়
	out, err := exec.Command("go", "env", "-json").Output()
	if err != nil {
		fmt.Printf("`go env -json` চালাতে ব্যর্থ: %v\n", err)
		return
	}

	var envMap map[string]string
	if err := json.Unmarshal(out, &envMap); err != nil {
		fmt.Printf("JSON পার্স করতে ব্যর্থ: %v\n", err)
		return
	}

	keys := []struct {
		key  string
		desc string
	}{
		{"GOOS", "টার্গেট অপারেটিং সিস্টেম (windows, linux, darwin)"},
		{"GOARCH", "টার্গেট CPU আর্কিটেকচার (amd64, arm64)"},
		{"CGO_ENABLED", "C কোড লিংকিং সক্রিয় (1) না নিষ্ক্রিয় (0)"},
		{"GOPROXY", "Module ডাউনলোডের প্রক্সি সার্ভার (ডিফল্ট: proxy.golang.org)"},
		{"GOSUMDB", "Checksum যাচাইয়ের ডাটাবেজ (sum.golang.org)"},
		{"GOMODCACHE", "ডাউনলোড করা modules সংরক্ষণের স্থান"},
		{"GOCACHE", "Incremental build-এর জন্য compiled object cache"},
		{"GOTOOLCHAIN", "স্বয়ংক্রিয় Go toolchain version নির্বাচন নীতি"},
	}

	for _, item := range keys {
		val := envMap[item.key]
		if val == "" {
			val = "(empty)"
		}
		fmt.Printf("%-13s = %s\n", item.key, val)
		fmt.Printf("                -> %s\n", item.desc)
	}

	fmt.Println("\n--- Cross-Compilation উদাহরণ ---")
	fmt.Println("PowerShell-এ Linux static binary বানাতে:")
	fmt.Println(`  $env:CGO_ENABLED="0"; $env:GOOS="linux"; $env:GOARCH="amd64"; go build -o app-linux .`)
}
