package stdhttp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewRouter(t *testing.T) {
	h := NewRouter()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/items/99", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"99"`) {
		t.Fatalf("unexpected response: code=%d body=%s", rec.Code, rec.Body.String())
	}
}
