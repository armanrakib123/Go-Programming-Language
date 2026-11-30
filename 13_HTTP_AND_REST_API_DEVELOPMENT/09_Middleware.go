//go:build ignore

package main

// ============================================================================
// বিষয়: Middleware Pipeline (Recovery + RequestID + Logging Chain)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 13_HTTP_AND_REST_API_DEVELOPMENT/09_Middleware.go
// ============================================================================

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

type Middleware func(http.Handler) http.Handler

func chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

func recoverMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func reqIDMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-ID", "req-001")
		next.ServeHTTP(w, r)
	})
}

func main() {
	h := chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("unexpected nil")
	}), recoverMW, reqIDMW)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	fmt.Printf("Recovered Status=%d, X-Request-ID=%s\n", rec.Code, rec.Header().Get("X-Request-ID"))
}
