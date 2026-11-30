package mockinterviews

import "testing"

func TestShortestPathWithObstacles(t *testing.T) {
	grid := [][]int{
		{0, 0, 0},
		{1, 1, 0},
		{0, 0, 0},
		{0, 1, 1},
		{0, 0, 0},
	}
	if got := ShortestPathWithObstacles(grid, 1); got != 6 {
		t.Fatalf("want 6, got %d", got)
	}
}
