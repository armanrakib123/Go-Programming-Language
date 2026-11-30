package echostyle

import (
	"encoding/json"
	"net/http"
)

// HandlerFunc Echo-স্টাইল হ্যান্ডলার: error রিটার্ন করে, যা কেন্দ্রীয়ভাবে হ্যান্ডেল হয়।
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

type App struct {
	routes       map[string]HandlerFunc
	ErrorHandler func(w http.ResponseWriter, err error)
}

func New() *App {
	return &App{
		routes: make(map[string]HandlerFunc),
		ErrorHandler: func(w http.ResponseWriter, err error) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		},
	}
}

func (a *App) GET(path string, h HandlerFunc) { a.routes["GET "+path] = h }

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h, ok := a.routes[r.Method+" "+r.URL.Path]
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := h(w, r); err != nil {
		a.ErrorHandler(w, err)
	}
}
