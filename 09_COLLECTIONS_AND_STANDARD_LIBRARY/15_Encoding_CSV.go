//go:build ignore

package main

// ============================================================================
// বিষয়: `encoding/csv` (বড় CSV ডেটা স্ট্রিমিং পড়া ও লেখা)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 09_COLLECTIONS_AND_STANDARD_LIBRARY/15_Encoding_CSV.go
// ============================================================================

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

func main() {
	var out bytes.Buffer
	w := csv.NewWriter(&out)
	_ = w.WriteAll([][]string{
		{"id", "role", "level"},
		{"1", "SWE", "L4"},
		{"2", "SRE", "L5"},
	})

	r := csv.NewReader(strings.NewReader(out.String()))
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		fmt.Println("CSV Row:", rec)
	}
}
