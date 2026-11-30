package distqueue

import (
	"testing"
	"time"
)

func TestQueueVisibilityAndAck(t *testing.T) {
	q := NewQueue()
	q.Enqueue("m1", "send-email")

	m, ok := q.Lease(25 * time.Millisecond)
	if !ok || m.ID != "m1" {
		t.Fatal("expected leased message")
	}
	if _, ok := q.Lease(25 * time.Millisecond); ok {
		t.Fatal("leased message should be invisible until timeout")
	}
	time.Sleep(35 * time.Millisecond)
	if m2, ok := q.Lease(25 * time.Millisecond); !ok || m2.ID != "m1" {
		t.Fatal("expected expired lease to be redelivered")
	}
	if !q.Ack("m1") {
		t.Fatal("expected Ack success")
	}
}
