//go:build ignore

package main

// ============================================================================
// বিষয়: Response Handling (Status Capture Wrapper ও Error Mapping)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 13_HTTP_AND_REST_API_DEVELOPMENT/08_Response_Handling.go
// ============================================================================

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
)

var ErrNotFound = errors.New("not found")

func respondError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	msg := "internal error"
	if errors.Is(err, ErrNotFound) {
		status = http.StatusNotFound
		msg = "resource not found"
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func main() {
	rec := httptest.NewRecorder()
	respondError(rec, fmt.Errorf("lookup: %w", ErrNotFound))
	fmt.Printf("Code=%d Body=%s", rec.Code, rec.Body.String())
}
