package prodapi

import (
	"net/http"
	"testing"
	"time"
)

func TestNewServerTimeouts(t *testing.T) {
	s := NewServer(":8080", http.NewServeMux())
	if s.ReadHeaderTimeout != 3*time.Second || s.IdleTimeout != 60*time.Second {
		t.Fatalf("unexpected timeouts: %+v", s)
	}
}
