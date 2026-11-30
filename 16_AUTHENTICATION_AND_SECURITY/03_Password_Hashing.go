//go:build ignore

package main

// ============================================================================
// বিষয়: Password Hashing (Salt + Key Stretching + Constant-Time Verify)
// ============================================================================
// (ক) কী এবং কেন:
// পাসওয়ার্ড কখনোই প্লেইনটেক্সটে বা সাধারণ `sha256(pw)` দিয়ে রাখা যাবে না!
// প্রতি ইউজারের জন্য আলাদা random `salt` ও slow KDF (Argon2id/bcrypt/PBKDF2)
// ব্যবহার করতে হয়। এখানে stdlib `crypto/hmac` + `crypto/sha256` দিয়ে PBKDF2-ধাঁচের
// iterated salted hashing দেখানো হলো।
//
// (গ) রান করার কমান্ড:
// go run 16_AUTHENTICATION_AND_SECURITY/03_Password_Hashing.go
// ============================================================================

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strings"
)

func stretchHash(password string, salt []byte, rounds int) []byte {
	mac := hmac.New(sha256.New, salt)
	mac.Write([]byte(password))
	dk := mac.Sum(nil)
	for i := 1; i < rounds; i++ {
		h := sha256.Sum256(dk)
		dk = h[:]
	}
	return dk
}

func HashPassword(pw string) string {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	dk := stretchHash(pw, salt, 10000)
	return hex.EncodeToString(salt) + "$" + hex.EncodeToString(dk)
}

func VerifyPassword(pw, stored string) bool {
	sHex, hHex, ok := strings.Cut(stored, "$")
	if !ok {
		return false
	}
	salt, _ := hex.DecodeString(sHex)
	want, _ := hex.DecodeString(hHex)
	got := stretchHash(pw, salt, 10000)
	return subtle.ConstantTimeCompare(got, want) == 1
}

func main() {
	h := HashPassword("S3cur3#FAANG!")
	fmt.Println("Stored Hash:", h)
	fmt.Println("Valid password?", VerifyPassword("S3cur3#FAANG!", h))
	fmt.Println("Wrong password?", VerifyPassword("123456", h))
}
