//go:build ignore

package main

// ============================================================================
// বিষয়: Filtering ও Sorting (Safe Allowlist — SQL Injection প্রতিরোধ)
// ============================================================================
// (খ) নিরাপত্তা টিপস: ইউজারের দেওয়া `sort=price` কখনো সরাসরি SQL স্ট্রিংয়ে বসাবেন না;
// Allowlist map দিয়ে ভ্যালিডেট করুন!
//
// (গ) রান করার কমান্ড:
// go run 13_HTTP_AND_REST_API_DEVELOPMENT/12_Filtering_Sorting.go
// ============================================================================

import (
	"fmt"
	"net/url"
)

var allowedSortCols = map[string]string{
	"price":      "price ASC",
	"-price":     "price DESC",
	"created_at": "created_at DESC",
}

func buildOrderClause(q url.Values) string {
	if col, ok := allowedSortCols[q.Get("sort")]; ok {
		return col
	}
	return "created_at DESC"
}

func main() {
	u, _ := url.Parse("/products?sort=-price")
	fmt.Println("Safe ORDER BY:", buildOrderClause(u.Query()))
}
