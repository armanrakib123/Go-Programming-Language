package matrix

import (
	"slices"
	"testing"
)

func TestMatrix(t *testing.T) {
	m := [][]int{{1, 2}, {3, 4}}
	Rotate90(m)
	if m[0][0] != 3 || m[0][1] != 1 {
		t.Fatalf("rotate failed: %v", m)
	}
	sp := SpiralOrder([][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}})
	if !slices.Equal(sp, []int{1, 2, 3, 6, 9, 8, 7, 4, 5}) {
		t.Fatalf("spiral failed: %v", sp)
	}
}
