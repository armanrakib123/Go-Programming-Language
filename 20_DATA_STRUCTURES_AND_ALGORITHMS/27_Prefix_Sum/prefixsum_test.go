package prefixsum

import "testing"

func TestSubarraySum(t *testing.T) {
	if SubarraySum([]int{1, 1, 1}, 2) != 2 || SubarraySum([]int{1, 2, 3}, 3) != 2 {
		t.Fatal("SubarraySum failed")
	}
}
