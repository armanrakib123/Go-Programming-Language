package gorillastyle

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGorillaRegexMatch(t *testing.T) {
	h := MatchNumericID(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	recOK := httptest.NewRecorder()
	h(recOK, httptest.NewRequest(http.MethodGet, "/users/123", nil))
	if recOK.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recOK.Code)
	}
	recBad := httptest.NewRecorder()
	h(recBad, httptest.NewRequest(http.MethodGet, "/users/abc", nil))
	if recBad.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", recBad.Code)
	}
}
