//go:build ignore

package main

// ============================================================================
// বিষয়: Break, Continue এবং Labeled Loops
// ============================================================================
// (ক) কী এবং কেন:
// লুপের প্রবাহ নিয়ন্ত্রণ করতে `break` (লুপ পুরোপুরি থামানো) এবং `continue`
// (বর্তমান iteration বাদ দিয়ে পরের iteration-এ যাওয়া) ব্যবহৃত হয়।
// Nested লুপ (যেমন 2D matrix বা grid search) থেকে এক লাফে বাইরের লুপে যেতে
// হলে Go-এর **Labeled `break` / `continue`** দারুণ কাজে আসে।
//
// (খ) কীভাবে কাজ করে:
// বাইরের লুপের ঠিক আগে `outer:` ধরনের একটি লেবেল বসাতে হয়। তারপর ভেতরের লুপ
// থেকে `break outer` লিখলে বাইরের লুপটিও সাথে সাথে বন্ধ হয়ে যায় — আলাদা কোনো
// `found := true` ফ্ল্যাগ ভেরিয়েবল রাখতে হয় না!
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - `select` বা `switch`-এর ভেতরে শুধু `break` দিলে সেটি কেবল `select`/`switch`
//   থেকে বের হয়, বাইরের `for` লুপ থেকে নয়! Worker goroutine বন্ধ না হয়ে
//   infinite loop-এ আটকে যাওয়া এটি একটি ক্লাসিক প্রোডাকশন বাগ — সমাধান হলো
//   `break workerLoop` ব্যবহার করা!
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/14_Break_Continue.go
// ============================================================================

import "fmt"

func main() {
	// ১. `continue` দিয়ে জোড় সংখ্যা বাদ দিয়ে শুধু বিজোড় প্রিন্ট
	fmt.Print("বিজোড় সংখ্যা (1-10): ")
	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			continue
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// ২. Labeled `break` — 2D ম্যাট্রিক্সে প্রথম নেগেটিভ বা টার্গেট সংখ্যা খোঁজা
	matrix := [][]int{
		{10, 20, 30},
		{40, 99, 60},
		{70, 80, 90},
	}
	target := 99

searchLoop:
	for r, row := range matrix {
		for c, val := range row {
			if val == target {
				fmt.Printf("টার্গেট %d পাওয়া গেছে [%d][%d] অবস্থানে — পুরো সার্চ বন্ধ!\n", target, r, c)
				break searchLoop // একসাথে উভয় লুপ থেকে বের হয়ে যাবে
			}
		}
	}

	// ৩. Labeled `continue` উদাহরণ
	fmt.Println("\nপ্রথম 15-এর গুণিতক দেখলেই সেই সারি স্কিপ করা:")
rowLoop:
	for r := 1; r <= 3; r++ {
		for c := 1; c <= 5; c++ {
			if r*c == 6 {
				continue rowLoop // পরের r-এ চলে যাবে
			}
			fmt.Printf("(%d*%d=%d) ", r, c, r*c)
		}
		fmt.Println()
	}
	fmt.Println()
}
