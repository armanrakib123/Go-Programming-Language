package discovery

import (
	"testing"
	"time"
)

func TestRegistryHeartbeatTTL(t *testing.T) {
	reg := NewRegistry(25 * time.Millisecond)
	reg.Register("auth", "a1", "10.0.0.1:8080")
	if len(reg.Healthy("auth")) != 1 {
		t.Fatal("expected 1 healthy instance")
	}
	time.Sleep(35 * time.Millisecond)
	if len(reg.Healthy("auth")) != 0 {
		t.Fatal("expected expired instance to be evicted")
	}
}
