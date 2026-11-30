package templates

import "testing"

func TestFenwickTree(t *testing.T) {
	ft := NewFenwickTree(5)
	for i, v := range []int{2, 4, 5, 7, 1} {
		ft.Add(i, v)
	}
	if ft.RangeSum(1, 3) != 16 {
		t.Fatalf("want 16, got %d", ft.RangeSum(1, 3))
	}
}
