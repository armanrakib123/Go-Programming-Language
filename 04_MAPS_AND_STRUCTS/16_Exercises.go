//go:build ignore

package main

// ============================================================================
// বিষয়: Maps & Structs অনুশীলনী (Group Anagrams + Struct Memory Padding Check)
// ============================================================================
// (ক) অনুশীলনী:
//   ১. `[26]int` (comparable array!) কে map-এর Key বানিয়ে Group Anagrams সমাধান।
//   ২. `unsafe.Sizeof` দিয়ে struct field alignment পার্থক্য দেখা।
//
// (গ) রান করার কমান্ড:
// go run 04_MAPS_AND_STRUCTS/16_Exercises.go
// ============================================================================

import (
	"fmt"
	"unsafe"
)

type BadLayout struct {
	Flag1 bool
	Count int64
	Flag2 bool
}

type GoodLayout struct {
	Count int64
	Flag1 bool
	Flag2 bool
}

func groupAnagrams(words []string) [][]string {
	groups := make(map[[26]int][]string)
	for _, w := range words {
		var freq [26]int
		for i := 0; i < len(w); i++ {
			freq[w[i]-'a']++
		}
		groups[freq] = append(groups[freq], w)
	}
	res := make([][]string, 0, len(groups))
	for _, g := range groups {
		res = append(res, g)
	}
	return res
}

func main() {
	fmt.Printf("BadLayout=%d bytes, GoodLayout=%d bytes\n",
		unsafe.Sizeof(BadLayout{}), unsafe.Sizeof(GoodLayout{}))

	words := []string{"eat", "tea", "tan", "ate", "nat", "bat"}
	fmt.Println("Group Anagrams:", groupAnagrams(words))
}
