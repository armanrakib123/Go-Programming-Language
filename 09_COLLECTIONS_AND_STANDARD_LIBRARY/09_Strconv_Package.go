//go:build ignore

package main

// ============================================================================
// বিষয়: `strconv` প্যাকেজ (AppendInt দিয়ে Zero-Allocation ফরম্যাটিং)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 09_COLLECTIONS_AND_STANDARD_LIBRARY/09_Strconv_Package.go
// ============================================================================

import (
	"fmt"
	"strconv"
)

func main() {
	buf := make([]byte, 0, 32)
	buf = append(buf, "id="...)
	buf = strconv.AppendInt(buf, 404, 10)
	fmt.Println(string(buf))
}
