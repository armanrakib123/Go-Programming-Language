package pprofdemo

import (
	"net/http"
	"net/http/pprof"
)

// NewAdminMux পাবলিক DefaultServeMux দূষিত না করে আলাদা অ্যাডমিন সার্ভারে pprof মাউন্ট করে।
func NewAdminMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	return mux
}
