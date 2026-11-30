package chistyle

import "net/http"

// Group স্ট্যান্ডার্ড http.ServeMux-এ prefix-ভিত্তিক সাব-রাউটার মাউন্ট করে (Chi-এর r.Route ধাঁচ)।
func Group(parent *http.ServeMux, prefix string, sub http.Handler) {
	parent.Handle(prefix+"/", http.StripPrefix(prefix, sub))
}
