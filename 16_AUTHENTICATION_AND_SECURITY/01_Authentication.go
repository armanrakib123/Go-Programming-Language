//go:build ignore

package main

// ============================================================================
// বিষয়: Authentication (পরিচয় যাচাই — আপনি কে? Bearer Token ও Middleware)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 16_AUTHENTICATION_AND_SECURITY/01_Authentication.go
// ============================================================================

import (
	"crypto/subtle"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func authMiddleware(validToken string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		token, ok := strings.CutPrefix(auth, "Bearer ")
		// Timing attack ঠেকাতে ConstantTimeCompare ব্যবহার করা হয়
		if !ok || subtle.ConstantTimeCompare([]byte(token), []byte(validToken)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	h := authMiddleware("sec-token-123", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("authenticated!"))
	}))

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer sec-token-123")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	fmt.Println(rec.Code, rec.Body.String())
}
