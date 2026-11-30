package hldprojects

import (
	"testing"
	"time"
)

func TestSlidingWindowLimiter(t *testing.T) {
	lim := NewSlidingWindowLimiter(2, 50*time.Millisecond)
	now := time.Now()
	if !lim.Allow("ip1", now) || !lim.Allow("ip1", now.Add(10*time.Millisecond)) {
		t.Fatal("first 2 requests must pass")
	}
	if lim.Allow("ip1", now.Add(20*time.Millisecond)) {
		t.Fatal("3rd request in window must be blocked")
	}
	if !lim.Allow("ip1", now.Add(65*time.Millisecond)) {
		t.Fatal("request after window slide must pass")
	}
}
