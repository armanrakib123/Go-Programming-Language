//go:build ignore

package main

// ============================================================================
// বিষয়: Go Workspaces (`go.work` - Multi-Module Development)
// ============================================================================
// (ক) কী এবং কেন:
// ধরুন আপনার একটি monorepo-তে দুটি আলাদা Go module আছে: একটি shared library
// (`./common`) এবং আরেকটি microservice (`./orders-api`)। Go 1.18-এর আগে local
// পরিবর্তন পরীক্ষা করতে `go.mod`-এ `replace` directive দিয়ে পরে আবার মুছতে হতো।
// `go.work` (Go Workspaces) এই সমস্যার আধুনিক সমাধান!
//
// (খ) কীভাবে কাজ করে:
// এই প্রোগ্রামটি দেখায় কীভাবে `go.work` কাজ করে, কখন এটি ব্যবহার করবেন, এবং
// কীভাবে local multi-module প্রজেক্টে `go work` কমান্ড চালাবেন।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - সাধারণত `go.work` ফাইল Git-এ commit করা হয় না (অথবা monorepo নীতি অনুযায়ী
//   হয়) কারণ এটি মূলত local development workflow-কে সহজ করার জন্য তৈরি।
// - Production build বা CI-তে `GOWORK=off` সেট করে যাচাই করা ভালো যাতে
//   `go.mod`-এর আসল dependencies ঠিক আছে কি না তা নিশ্চিত হয়।
//
// (ঘ) রান করার কমান্ড:
// go run 00_ENVIRONMENT_AND_SETUP/08_Go_Workspaces.go
// ============================================================================

import (
	"fmt"
	"os/exec"
	"strings"
)

func main() {
	fmt.Println("=== Go Workspaces (`go.work`) ===")

	// `go env GOWORK` দিয়ে দেখা যায় বর্তমানে কোনো workspace সক্রিয় আছে কি না
	out, err := exec.Command("go", "env", "GOWORK").Output()
	if err == nil {
		gowork := strings.TrimSpace(string(out))
		if gowork == "" {
			fmt.Println("বর্তমান GOWORK: (নিষ্ক্রিয় — সাধারণ single-module মোডে চলছে)")
		} else {
			fmt.Printf("বর্তমান GOWORK: %s\n", gowork)
		}
	}

	// `go.work` ফাইলের নমুনা স্ট্রাকচার
	sampleGoWork := `go 1.26

use (
    ./services/auth
    ./services/billing
    ./pkg/shared-events
)`

	fmt.Println("\n--- একটি নমুনা `go.work` ফাইল ---")
	fmt.Println(sampleGoWork)

	fmt.Println("\n--- Workspace কমান্ডসমূহ ---")
	fmt.Println("১. `go work init ./modA ./modB` -> নতুন workspace তৈরি করে")
	fmt.Println("২. `go work use ./modC`         -> বিদ্যমান workspace-এ নতুন module যোগ করে")
	fmt.Println("৩. `go work use -r .`           -> রিকার্সিভভাবে সব `go.mod` খুঁজে যোগ করে")
	fmt.Println("৪. `go work sync`               -> workspace-এর মডিউলগুলোর মধ্যে version sync করে")
	fmt.Println("৫. `GOWORK=off go test ./...`   -> workspace অগ্রাহ্য করে আসল `go.mod` দিয়ে টেস্ট করে")
}
