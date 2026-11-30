package ginstyle

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGinStyleEngine(t *testing.T) {
	e := New()
	e.Use(func(c *Context) {
		c.Writer.Header().Set("X-Engine", "GinStyle")
		c.Next()
	})
	e.GET("/ping", func(c *Context) {
		c.JSON(http.StatusOK, map[string]string{"message": "pong"})
	})

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ping", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("X-Engine") != "GinStyle" || !strings.Contains(rec.Body.String(), "pong") {
		t.Fatalf("unexpected result: %d %s", rec.Code, rec.Body.String())
	}
}
