package bfsdfs

import "testing"

func TestBFSDFS(t *testing.T) {
	islands := [][]byte{
		{'1', '1', '0', '0'},
		{'1', '0', '0', '1'},
		{'0', '0', '1', '1'},
	}
	if NumIslands(islands) != 2 {
		t.Fatal("expected 2 islands")
	}
	grid := [][]int{{0, 0, 0}, {1, 1, 0}, {0, 0, 0}}
	if d := ShortestGridPath(grid); d != 4 {
		t.Fatalf("want distance 4, got %d", d)
	}
}
