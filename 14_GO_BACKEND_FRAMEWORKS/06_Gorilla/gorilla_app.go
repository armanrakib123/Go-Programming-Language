package gorillastyle

import (
	"net/http"
	"regexp"
)

// RegexRoute রেগুলার এক্সপ্রেশন দিয়ে URL ভ্যালিডেট করে (Gorilla Mux ধাঁচ)।
type RegexRoute struct {
	Pattern *regexp.Regexp
	Handler http.HandlerFunc
}

func MatchNumericID(next http.HandlerFunc) http.HandlerFunc {
	re := regexp.MustCompile(`^/users/[0-9]+$`)
	return func(w http.ResponseWriter, r *http.Request) {
		if !re.MatchString(r.URL.Path) {
			http.NotFound(w, r)
			return
		}
		next(w, r)
	}
}
