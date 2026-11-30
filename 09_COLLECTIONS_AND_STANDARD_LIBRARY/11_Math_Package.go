//go:build ignore

package main

// ============================================================================
// বিষয়: `math` এবং `math/bits` (Bit Manipulation ও CP ফাংশন)
// ============================================================================
// (খ) CP টিপস: `bits.OnesCount` (popcount), `bits.TrailingZeros`, `bits.Len`
// সরাসরি CPU হার্ডওয়্যার ইন্সট্রাকশন ব্যবহার করে (O(1))!
//
// (গ) রান করার কমান্ড:
// go run 09_COLLECTIONS_AND_STANDARD_LIBRARY/11_Math_Package.go
// ============================================================================

import (
	"fmt"
	"math"
	"math/bits"
)

func main() {
	fmt.Printf("MaxInt64=%d, Sqrt(144)=%.0f, Pow(2,10)=%.0f\n",
		math.MaxInt64, math.Sqrt(144), math.Pow(2, 10))
	var mask uint = 0b101101
	fmt.Printf("OnesCount(%b)=%d, BitLen=%d\n", mask, bits.OnesCount(mask), bits.Len(mask))
}
