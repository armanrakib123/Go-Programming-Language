//go:build ignore

package main

// ============================================================================
// বিষয়: `encoding/json` (Marshal/Unmarshal, Streaming `Decoder`, `DisallowUnknownFields`)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 09_COLLECTIONS_AND_STANDARD_LIBRARY/14_Encoding_JSON.go
// ============================================================================

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Order struct {
	ID     string  `json:"id"`
	Amount float64 `json:"amount"`
}

func main() {
	raw := `{"id":"ORD-99","amount":125.5,"extra":"bad"}`
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()

	var o Order
	if err := dec.Decode(&o); err != nil {
		fmt.Println("Strict JSON rejected extra field:", err)
	}

	b, _ := json.Marshal(Order{ID: "ORD-100", Amount: 500})
	fmt.Println("Marshaled:", string(b))
}
