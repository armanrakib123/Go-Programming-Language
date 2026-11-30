//go:build ignore

package main

// ============================================================================
// বিষয়: `maps` প্যাকেজ (Go 1.21+ Clone, Equal, Keys, DeleteFunc)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 09_COLLECTIONS_AND_STANDARD_LIBRARY/03_Maps_Package.go
// ============================================================================

import (
	"fmt"
	"maps"
)

func main() {
	a := map[string]int{"x": 1, "y": 2, "z": 3}
	b := maps.Clone(a)
	fmt.Println("Equal?", maps.Equal(a, b))

	maps.DeleteFunc(b, func(k string, v int) bool {
		return v%2 == 0
	})
	fmt.Println("a:", a, "| b after DeleteFunc:", b)
}
