package echostyle

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEchoStyleErrorFlow(t *testing.T) {
	app := New()
	app.GET("/fail", func(w http.ResponseWriter, r *http.Request) error {
		return errors.New("upstream error")
	})
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/fail", nil))
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "upstream error") {
		t.Fatalf("unexpected: %d %s", rec.Code, rec.Body.String())
	}
}
