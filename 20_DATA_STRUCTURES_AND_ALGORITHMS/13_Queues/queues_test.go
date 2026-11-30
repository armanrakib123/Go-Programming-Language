package queues

import "testing"

func TestCircularQueue(t *testing.T) {
	q := NewCircularQueue(2)
	if !q.Enqueue(10) || !q.Enqueue(20) || q.Enqueue(30) {
		t.Fatal("unexpected enqueue behavior")
	}
	v, ok := q.Dequeue()
	if !ok || v != 10 {
		t.Fatalf("want 10, got %d", v)
	}
	if !q.Enqueue(30) {
		t.Fatal("wrap-around enqueue failed")
	}
}
