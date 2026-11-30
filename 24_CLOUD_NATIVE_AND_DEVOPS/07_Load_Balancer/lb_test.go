package lb

import "testing"

func TestRoundRobin(t *testing.T) {
	rr := NewRoundRobin([]string{"a", "b"})
	if rr.Next() != "a" || rr.Next() != "b" || rr.Next() != "a" {
		t.Fatal("round robin sequence mismatch")
	}
}
