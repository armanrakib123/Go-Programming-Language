//go:build ignore

package main

// ============================================================================
// বিষয়: CSRF Protection (Double-Submit Cookie ও Constant-Time Token Check)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 16_AUTHENTICATION_AND_SECURITY/10_CSRF.go
// ============================================================================

import (
	"crypto/subtle"
	"fmt"
	"net/http"
	"net/http/httptest"
)

func csrfGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		cookie, err := r.Cookie("csrf_token")
		header := r.Header.Get("X-CSRF-Token")
		if err != nil || header == "" || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(header)) != 1 {
			http.Error(w, "csrf validation failed", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	h := csrfGuard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("state changed"))
	}))

	req := httptest.NewRequest(http.MethodPost, "/transfer", nil)
	req.AddCookie(&http.Cookie{Name: "csrf_token", Value: "tok123"})
	req.Header.Set("X-CSRF-Token", "tok123")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	fmt.Println(rec.Code, rec.Body.String())
}
