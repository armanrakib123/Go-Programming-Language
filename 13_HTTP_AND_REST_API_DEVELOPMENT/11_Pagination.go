//go:build ignore

package main

// ============================================================================
// বিষয়: Pagination (Offset vs Cursor/Keyset Pagination — স্কেলেবল API)
// ============================================================================
// (খ) FAANG টিপস: বড় টেবিলে `OFFSET 1000000` করলে DB-কে সব সারি স্ক্যান করতে হয়।
// তাই প্রোডাকশনে সবসময় **Cursor Pagination** (`WHERE id > last_id LIMIT 20`) ব্যবহার করুন!
//
// (গ) রান করার কমান্ড:
// go run 13_HTTP_AND_REST_API_DEVELOPMENT/11_Pagination.go
// ============================================================================

import "fmt"

type PageResult[T any] struct {
	Items      []T `json:"items"`
	NextCursor int `json:"next_cursor"`
	HasMore    bool
}

func paginateCursor(all []int, afterID, limit int) PageResult[int] {
	var out []int
	for _, id := range all {
		if id > afterID {
			out = append(out, id)
			if len(out) == limit {
				break
			}
		}
	}
	next := 0
	hasMore := false
	if len(out) > 0 && out[len(out)-1] < all[len(all)-1] {
		next = out[len(out)-1]
		hasMore = true
	}
	return PageResult[int]{Items: out, NextCursor: next, HasMore: hasMore}
}

func main() {
	ids := []int{1, 2, 3, 4, 5, 6, 7}
	p1 := paginateCursor(ids, 0, 3)
	p2 := paginateCursor(ids, p1.NextCursor, 3)
	fmt.Printf("Page1=%+v\nPage2=%+v\n", p1, p2)
}
