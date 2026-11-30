//go:build ignore

// ============================================================================
// বিষয়: `new()` বনাম `make()` — কী পার্থক্য এবং কখন কোনটা?
// ============================================================================
// (a) কী এবং কেন:
//     Go-তে মেমোরি অ্যালোকেট করার দুটি built-in ফাংশন আছে: `new` এবং `make`।
//     FAANG ইন্টারভিউয়ের সবচেয়ে ক্লাসিক প্রশ্নগুলোর একটি হলো এদের পার্থক্য।
//
// (b) মূল পার্থক্য:
//     1. `new(T)`:
//        - যেকোনো টাইপ `T`-এর জন্য কাজ করে।
//        - মেমোরি জিরো (zeroed memory) করে এবং তার পয়েন্টার **`*T`** রিটার্ন করে।
//        - ইন্টারনাল ডেটা স্ট্রাকচার (যেমন slice array, map hash table) ইনিশিয়ালাইজ করে না!
//
//     2. `make(T, args...)`:
//        - শুধুমাত্র ৩টি রেফারেন্স টাইপের জন্য কাজ করে: **`slice`**, **`map`**, **`chan`**।
//        - পয়েন্টার নয়, সরাসরি **ইনিশিয়ালাইজড ভ্যালু (`T`)** রিটার্ন করে।
//        - ভেতরের ডেটা স্ট্রাকচার (backing array / hmap / hchan) তৈরি করে ব্যবহারের উপযোগী করে।
//
// (c) প্রোডাকশন টিপস:
//     - Go 1.26-এও `&User{}` সিনট্যাক্স `new(User)`-এর চেয়ে বেশি idiomatic।
//     - তবে `new(int)` বা `new(bool)` প্রিমিটিভ টাইপের পয়েন্টার বানাতে দারুণ কাজে লাগে
//       (যেমন protobuf/API optional field)।
//
// রান করার কমান্ড: go run 05_POINTERS_AND_MEMORY/12_New_vs_Make.go
// ============================================================================

package main

import "fmt"

type Config struct {
	Retries int
	Timeout int
}

func main() {
	// ১. new(T) এর ব্যবহার
	pInt := new(int) // *int রিটার্ন করে, মান = 0
	*pInt = 42
	fmt.Printf("new(int): টাইপ=%T, মান=%d\n", pInt, *pInt)

	pCfg := new(Config) // &Config{} এর সমতুল্য
	pCfg.Retries = 3
	fmt.Printf("new(Config): %+v\n", *pCfg)

	// ২. কেন slice বা map-এ new() ব্যবহার করা বিপজ্জনক?
	pMap := new(map[string]int) // এটি *map[string]int রিটার্ন করে যা nil map-কে পয়েন্ট করে!
	fmt.Printf("new(map) হলো nil map-এর পয়েন্টার: *pMap == nil ? %v\n", *pMap == nil)
	// (*pMap)["k"] = 1 // PANIC: assignment to entry in nil map!

	// ৩. make() দিয়ে slice, map, chan তৈরি
	slice := make([]int, 3, 5) // len=3, cap=5, [0, 0, 0]
	slice[0] = 10
	fmt.Printf("make([]int, 3, 5): %v (len=%d, cap=%d)\n", slice, len(slice), cap(slice))

	m := make(map[string]int, 10) // initial capacity hint = 10 (hash buckets pre-allocate করে)
	m["go"] = 2026
	fmt.Printf("make(map): %v\n", m)

	ch := make(chan string, 2) // buffered channel of capacity 2
	ch <- "hello"
	fmt.Printf("make(chan): পড়া হলো -> %q\n", <-ch)
}
