//go:build ignore

package main

// ============================================================================
// বিষয়: `strings` প্যাকেজ (Replacer, Reader, Clone)
// ============================================================================
// (খ) FAANG টিপস: `strings.Replacer` একটি পাসে একাধিক রিপ্লেসমেন্ট করে এবং
// goroutine-safe!
//
// (গ) রান করার কমান্ড:
// go run 09_COLLECTIONS_AND_STANDARD_LIBRARY/08_Strings_Package.go
// ============================================================================

import (
	"fmt"
	"strings"
)

func main() {
	sanitizer := strings.NewReplacer("<", "&lt;", ">", "&gt;")
	fmt.Println(sanitizer.Replace("<script>alert(1)</script>"))
	fmt.Println("HasPrefix:", strings.HasPrefix("/api/v1/users", "/api/v1"))
}
