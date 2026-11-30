package fiberstyle

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFiberStyle(t *testing.T) {
	if CloneString("abc") != "abc" {
		t.Fatal("clone mismatch")
	}
	rec := httptest.NewRecorder()
	HealthHandler(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
}
