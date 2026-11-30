//go:build ignore

package main

// ============================================================================
// বিষয়: JSON API (Body Size Limit + Strict Decode + Structured JSON Response)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 13_HTTP_AND_REST_API_DEVELOPMENT/05_JSON_API.go
// ============================================================================

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

type CreateTaskReq struct {
	Title string `json:"title"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func createTaskHandler(w http.ResponseWriter, r *http.Request) {
	// DoS ঠেকাতে ১ MB লিমিট
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req CreateTaskReq
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || req.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": 1, "title": req.Title})
}

func main() {
	req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"Learn Go"}`))
	rec := httptest.NewRecorder()
	createTaskHandler(rec, req)
	fmt.Printf("Status=%d Body=%s", rec.Code, rec.Body.String())
}
