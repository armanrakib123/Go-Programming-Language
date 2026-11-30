package kafkademo

import "testing"

func TestPartitionedLogOrdering(t *testing.T) {
	log := NewPartitionedLog(4)
	p1, o1 := log.Append("user-42", "created")
	p2, o2 := log.Append("user-42", "updated")
	if p1 != p2 || o1 != 0 || o2 != 1 {
		t.Fatalf("same key must route to same partition in order: p1=%d o1=%d p2=%d o2=%d", p1, o1, p2, o2)
	}
}
