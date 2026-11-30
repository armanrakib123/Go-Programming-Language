//go:build ignore

package main

// ============================================================================
// বিষয়: HTTP Headers (সেট করা, পড়া ও Canonicalization নিয়ম)
// ============================================================================
// (খ) টিপস: `w.Header().Set(...)` অবশ্যই `w.WriteHeader(...)` বা `w.Write(...)`
// কল করার **আগে** করতে হবে!
//
// (গ) রান করার কমান্ড:
// go run 12_ASYNC_AND_NETWORK_PROGRAMMING/07_HTTP_Headers.go
// ============================================================================

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get("X-Request-ID")
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Trace-ID", reqID)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", "trace-777")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	fmt.Println("Header X-Trace-ID:", rec.Header().Get("X-Trace-ID"), "| Body:", rec.Body.String())
}
