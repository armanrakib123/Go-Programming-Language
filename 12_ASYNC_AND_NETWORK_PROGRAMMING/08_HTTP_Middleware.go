//go:build ignore

package main

// ============================================================================
// বিষয়: HTTP Middleware (`func(http.Handler) http.Handler` Chaining)
// ============================================================================
// (ক) কী এবং কেন:
// Logging, Auth, Recovery, Metrics সব handlers-এ আলাদা না লিখে Middleware
// চেইনে রাখা হয়।
//
// (গ) রান করার কমান্ড:
// go run 12_ASYNC_AND_NETWORK_PROGRAMMING/08_HTTP_Middleware.go
// ============================================================================

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

func loggingMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		fmt.Printf("[HTTP] %s %s (%v)\n", r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	final := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("hello middleware"))
	})

	rec := httptest.NewRecorder()
	loggingMW(final).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/orders", nil))
	fmt.Println("Body:", rec.Body.String())
}
