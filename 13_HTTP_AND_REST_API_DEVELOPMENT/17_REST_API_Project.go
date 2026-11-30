//go:build ignore

package main

// ============================================================================
// বিষয়: সম্পূর্ণ Mini REST API Project (CRUD + Middleware + Validation + Tests)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 13_HTTP_AND_REST_API_DEVELOPMENT/17_REST_API_Project.go
// ============================================================================

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
}

type BookAPI struct {
	mu     sync.RWMutex
	nextID int
	books  map[int]Book
}

func NewBookAPI() *BookAPI {
	return &BookAPI{nextID: 1, books: make(map[int]Book)}
}

func (a *BookAPI) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/books", a.create)
	mux.HandleFunc("GET /v1/books", a.list)
	return mux
}

func (a *BookAPI) create(w http.ResponseWriter, r *http.Request) {
	var in Book
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Title == "" {
		http.Error(w, `{"error":"title required"}`, http.StatusBadRequest)
		return
	}
	a.mu.Lock()
	in.ID = a.nextID
	a.nextID++
	a.books[in.ID] = in
	a.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(in)
}

func (a *BookAPI) list(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	out := make([]Book, 0, len(a.books))
	for _, b := range a.books {
		out = append(out, b)
	}
	a.mu.RUnlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func main() {
	h := NewBookAPI().Routes()

	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, httptest.NewRequest(http.MethodPost, "/v1/books", strings.NewReader(`{"title":"The Go Programming Language","author":"Donovan & Kernighan"}`)))
	fmt.Println("POST /v1/books:", rec1.Code, rec1.Body.String())

	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/v1/books", nil))
	fmt.Println("GET  /v1/books:", rec2.Code, rec2.Body.String())
}
