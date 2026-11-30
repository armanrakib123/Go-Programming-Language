package greedy

import "testing"

func TestGreedy(t *testing.T) {
	if !CanJump([]int{2, 3, 1, 1, 4}) || CanJump([]int{3, 2, 1, 0, 4}) {
		t.Fatal("CanJump failed")
	}
	if CanCompleteCircuit([]int{1, 2, 3, 4, 5}, []int{3, 4, 5, 1, 2}) != 3 {
		t.Fatal("Gas station failed")
	}
}
