//go:build ignore

package main

// ============================================================================
// বিষয়: OAuth 2.0 Authorization Code + PKCE Flow (S256 Challenge)
// ============================================================================
// (ক) কী এবং কেন:
// আধুনিক স্পা/মোবাইল/ওয়েব অ্যাপে Authorization Code Flow + **PKCE**
// (Proof Key for Code Exchange) হলো স্ট্যান্ডার্ড—যাতে Authorization Code
// চুরি হলেও attacker সেটি দিয়ে Access Token নিতে না পারে।
//
// (গ) রান করার কমান্ড:
// go run 16_AUTHENTICATION_AND_SECURITY/06_OAuth2.go
// ============================================================================

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

func generatePKCE() (verifier, challenge string) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	verifier = base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(sum[:])
	return verifier, challenge
}

func main() {
	v, c := generatePKCE()
	fmt.Println("PKCE code_verifier :", v)
	fmt.Println("PKCE code_challenge:", c)
}
