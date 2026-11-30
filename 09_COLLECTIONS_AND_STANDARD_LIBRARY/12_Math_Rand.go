//go:build ignore

package main

// ============================================================================
// বিষয়: `math/rand/v2` বনাম `crypto/rand` (কখন কোনটি ব্যবহার করবেন?)
// ============================================================================
// (ক) কী এবং কেন:
// - `math/rand/v2` (Go 1.22+): দ্রুত, concurrent-safe (global functions), সিমুলেশন,
//   backoff jitter ও কুইকসর্ট পিভটের জন্য। নিরাপত্তা টোকেনের জন্য নয়!
// - `crypto/rand`: OS-এর CSPRNG ব্যবহার করে — API Key, Session ID, Salt-এর জন্য।
//
// (গ) রান করার কমান্ড:
// go run 09_COLLECTIONS_AND_STANDARD_LIBRARY/12_Math_Rand.go
// ============================================================================

import (
	cryptorand "crypto/rand"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
)

func main() {
	fmt.Println("Simulation dice [1..6]:", rand.IntN(6)+1)

	token := make([]byte, 16)
	_, _ = cryptorand.Read(token)
	fmt.Println("Cryptographic token:", hex.EncodeToString(token))
}
