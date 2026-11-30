package disttracing

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTraceMiddleware(t *testing.T) {
	var seen string
	h := TraceMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = TraceID(r.Context())
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Trace-ID", "tr-888")
	h.ServeHTTP(httptest.NewRecorder(), req)
	if seen != "tr-888" {
		t.Fatalf("want tr-888, got %q", seen)
	}
}
