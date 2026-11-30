package promdemo

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMetricsExporter(t *testing.T) {
	m := &MetricsExporter{}
	m.RequestsTotal.Add(42)
	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if !strings.Contains(rec.Body.String(), "http_requests_total 42") {
		t.Fatalf("unexpected metrics output: %s", rec.Body.String())
	}
}
