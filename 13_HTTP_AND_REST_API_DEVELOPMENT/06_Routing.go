//go:build ignore

package main

// ============================================================================
// বিষয়: Routing (Go 1.22+ Enhanced `http.ServeMux` — Method & Path Parameters)
// ============================================================================
// (ক) কী এবং কেন:
// Go 1.22 থেকে স্ট্যান্ডার্ড লাইব্রেরিতেই `"GET /users/{id}"` এবং `r.PathValue("id")`
// যুক্ত হয়েছে—ফলে সাধারণ REST API-তে থার্ড-পার্টি রাউটার ছাড়াই পরিষ্কার কাজ হয়!
//
// (গ) রান করার কমান্ড:
// go run 13_HTTP_AND_REST_API_DEVELOPMENT/06_Routing.go
// ============================================================================

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/users/{id}", func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "User ID = %s", r.PathValue("id"))
	})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/users/42", nil))
	fmt.Println(rec.Code, rec.Body.String())
}
