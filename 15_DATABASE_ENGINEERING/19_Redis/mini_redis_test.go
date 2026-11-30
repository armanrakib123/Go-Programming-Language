package redispattern

import (
	"testing"
	"time"
)

func TestMiniRedisTTL(t *testing.T) {
	r := NewMiniRedis()
	r.Set("session:1", "alice", 20*time.Millisecond)
	if v, ok := r.Get("session:1"); !ok || v != "alice" {
		t.Fatalf("expected alice, got %q %v", v, ok)
	}
	time.Sleep(35 * time.Millisecond)
	if _, ok := r.Get("session:1"); ok {
		t.Fatal("expected key to be expired")
	}
}
