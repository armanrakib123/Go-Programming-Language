package heaps

import "testing"

func TestKthLargest(t *testing.T) {
	got := KthLargest([]int{3, 2, 1, 5, 6, 4}, 2)
	if got != 5 {
		t.Fatalf("want 5, got %d", got)
	}
}
