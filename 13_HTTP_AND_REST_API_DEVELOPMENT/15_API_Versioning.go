//go:build ignore

package main

// ============================================================================
// বিষয়: API Versioning (URL Path `/v1/` বনাম Header Versioning)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 13_HTTP_AND_REST_API_DEVELOPMENT/15_API_Versioning.go
// ============================================================================

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/profile", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"version":"v1","name":"Tanim"}`))
	})
	mux.HandleFunc("GET /api/v2/profile", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"version":"v2","full_name":"Tanim Hasan","verified":true}`))
	})

	for _, path := range []string{"/api/v1/profile", "/api/v2/profile"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		fmt.Println(path, "->", rec.Body.String())
	}
}
