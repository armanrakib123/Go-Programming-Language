package chistyle

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestChiStyleGroup(t *testing.T) {
	root := http.NewServeMux()
	sub := http.NewServeMux()
	sub.HandleFunc("GET /list", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("orders-list"))
	})
	Group(root, "/v1/orders", sub)

	rec := httptest.NewRecorder()
	root.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/orders/list", nil))
	if rec.Body.String() != "orders-list" {
		t.Fatalf("got %q", rec.Body.String())
	}
}
