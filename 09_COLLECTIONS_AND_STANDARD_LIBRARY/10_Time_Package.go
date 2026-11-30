//go:build ignore

package main

// ============================================================================
// বিষয়: `time` প্যাকেজ (Monotonic Clock, RFC3339, Go Reference Time)
// ============================================================================
// (খ) FAANG ইন্টারভিউ টিপস:
// Go-এর লেআউট ফরম্যাট `YYYY-MM-DD` নয়, বরং রেফারেন্স টাইম:
// **`Mon Jan 2 15:04:05 MST 2006`** (মনে রাখার কৌশল: 1 2 3 4 5 6 7!)
// এবং `time.Since(start)` অটোমেটিক Monotonic Clock ব্যবহার করে (NTP clock jump নিরাপদ)।
//
// (গ) রান করার কমান্ড:
// go run 09_COLLECTIONS_AND_STANDARD_LIBRARY/10_Time_Package.go
// ============================================================================

import (
	"fmt"
	"time"
)

func main() {
	start := time.Now()
	fmt.Println("UTC RFC3339:", start.UTC().Format(time.RFC3339))
	fmt.Println("Custom Format:", start.Format("2006-01-02 15:04:05"))

	parsed, err := time.Parse("2006-01-02", "2026-11-28")
	fmt.Println("Parsed:", parsed, "err:", err)
	fmt.Println("Elapsed:", time.Since(start))
}
