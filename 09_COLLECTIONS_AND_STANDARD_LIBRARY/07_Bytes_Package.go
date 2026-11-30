//go:build ignore

package main

// ============================================================================
// বিষয়: `bytes` প্যাকেজ (বাইট বাফার, রিডার ও বাইট স্লাইস অপারেশন)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 09_COLLECTIONS_AND_STANDARD_LIBRARY/07_Bytes_Package.go
// ============================================================================

import (
	"bytes"
	"fmt"
)

func main() {
	var buf bytes.Buffer
	buf.WriteString("key=value\n")
	buf.WriteString("mode=prod")

	lines := bytes.Split(buf.Bytes(), []byte("\n"))
	for _, line := range lines {
		fmt.Printf("Line: %s\n", line)
	}
}
