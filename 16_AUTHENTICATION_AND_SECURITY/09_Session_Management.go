//go:build ignore

package main

// ============================================================================
// বিষয়: Session Management (Opaque Session ID + Secure Cookie Flags)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 16_AUTHENTICATION_AND_SECURITY/09_Session_Management.go
// ============================================================================

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"time"
)

func newSessionCookie(sid string) *http.Cookie {
	return &http.Cookie{
		Name:     "sid",
		Value:    sid,
		Path:     "/",
		HttpOnly: true,                    // XSS থেকে JS cookie পড়া আটকায়
		Secure:   true,                    // কেবল HTTPS-এ পাঠাবে
		SameSite: http.SameSiteLaxMode,    // CSRF কমায়
		Expires:  time.Now().Add(24 * time.Hour),
	}
}

func main() {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	sid := base64.RawURLEncoding.EncodeToString(b)
	c := newSessionCookie(sid)
	fmt.Println("Set-Cookie:", c.String())
}
