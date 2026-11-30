package toposort

import "testing"

func TestFindOrder(t *testing.T) {
	order := FindOrder(4, [][]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}})
	if len(order) != 4 || order[0] != 0 || order[3] != 3 {
		t.Fatalf("unexpected topological order: %v", order)
	}
	if cyc := FindOrder(2, [][]int{{0, 1}, {1, 0}}); cyc != nil {
		t.Fatalf("expected nil on cycle, got %v", cyc)
	}
}
