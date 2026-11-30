//go:build ignore

package main

// ============================================================================
// বিষয়: `sort` প্যাকেজ (Custom Comparator ও `sort.Search` Binary Search)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 09_COLLECTIONS_AND_STANDARD_LIBRARY/01_Sort_Package.go
// ============================================================================

import (
	"fmt"
	"sort"
)

type Candidate struct {
	Name  string
	Score int
}

func main() {
	cands := []Candidate{{"আবির", 88}, {"জামিল", 95}, {"মিনা", 95}}
	// Score বড় থেকে ছোট, সমান হলে Name ছোট থেকে বড় (Stable sort)
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].Score != cands[j].Score {
			return cands[i].Score > cands[j].Score
		}
		return cands[i].Name < cands[j].Name
	})
	fmt.Println("Sorted Candidates:", cands)

	sortedNums := []int{10, 20, 30, 40, 50}
	idx := sort.SearchInts(sortedNums, 30)
	fmt.Println("30-এর index:", idx)
}
