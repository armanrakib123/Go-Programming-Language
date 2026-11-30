package revision

import "testing"

func TestLowerBound(t *testing.T) {
	if BinarySearchLowerBound([]int{1, 2, 2, 5}, 2) != 1 {
		t.Fatal("lower bound failed")
	}
}
