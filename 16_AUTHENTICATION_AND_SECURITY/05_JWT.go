//go:build ignore

package main

// ============================================================================
// বিষয়: JWT (JSON Web Token — Pure Go HS256 Sign & Verify + Expiry Check)
// ============================================================================
// (খ) FAANG নিরাপত্তা টিপস:
// - JWT এনক্রিপ্টেড নয়, কেবল base64url এনকোডেড ও signed! তাই ক্রেডিট কার্ড বা
//   পাসওয়ার্ড কখনো JWT payload-এ রাখবেন না।
// - সবসময় `alg` হেডার যাচাই করুন (`alg: "none"` অ্যাটাক ঠেকাতে!)।
//
// (গ) রান করার কমান্ড:
// go run 16_AUTHENTICATION_AND_SECURITY/05_JWT.go
// ============================================================================

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Claims struct {
	Sub string `json:"sub"`
	Exp int64  `json:"exp"`
}

func signHS256(claims Claims, secret []byte) string {
	hdr := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	b, _ := json.Marshal(claims)
	pay := base64.RawURLEncoding.EncodeToString(b)
	unsigned := hdr + "." + pay

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(unsigned))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return unsigned + "." + sig
}

func verifyHS256(token string, secret []byte) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, errors.New("malformed token")
	}
	unsigned := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(unsigned))
	expectedSig := mac.Sum(nil)

	gotSig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(gotSig, expectedSig) {
		return Claims{}, errors.New("invalid signature")
	}
	payloadBytes, _ := base64.RawURLEncoding.DecodeString(parts[1])
	var c Claims
	_ = json.Unmarshal(payloadBytes, &c)
	if time.Now().Unix() > c.Exp {
		return Claims{}, errors.New("token expired")
	}
	return c, nil
}

func main() {
	secret := []byte("super-secret-signing-key")
	tok := signHS256(Claims{Sub: "user-42", Exp: time.Now().Add(time.Minute).Unix()}, secret)
	fmt.Println("JWT:", tok)
	claims, err := verifyHS256(tok, secret)
	fmt.Printf("Verified Claims: %+v, err=%v\n", claims, err)
}
