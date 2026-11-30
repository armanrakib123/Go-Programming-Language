package pprofdemo

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdminMuxPprofIndex(t *testing.T) {
	rec := httptest.NewRecorder()
	NewAdminMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/pprof/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}
