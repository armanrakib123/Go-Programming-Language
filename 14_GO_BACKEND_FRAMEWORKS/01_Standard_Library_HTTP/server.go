package stdhttp

import (
	"encoding/json"
	"net/http"
)

// NewRouter Go 1.22+ enhanced ServeMux ব্যবহার করে প্রোডাকশন রাউটার তৈরি করে।
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"item_id": r.PathValue("id")})
	})
	return mux
}
