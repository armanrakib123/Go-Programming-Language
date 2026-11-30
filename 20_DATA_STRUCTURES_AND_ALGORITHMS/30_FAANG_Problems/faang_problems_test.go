package faangproblems

import "testing"

func TestFAANGProblems(t *testing.T) {
	if TrapRainWater([]int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}) != 6 {
		t.Fatal("TrapRainWater failed")
	}
	if !WordBreak("applepenapple", []string{"apple", "pen"}) {
		t.Fatal("WordBreak failed")
	}
}
