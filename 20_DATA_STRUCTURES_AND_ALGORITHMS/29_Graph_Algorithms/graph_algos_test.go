package graphalgos

import (
	"slices"
	"testing"
)

func TestDijkstra(t *testing.T) {
	adj := [][]Edge{
		{{1, 4}, {2, 1}},
		{{3, 1}},
		{{1, 2}, {3, 5}},
		{},
	}
	got := Dijkstra(4, 0, adj)
	want := []int{0, 3, 1, 4}
	if !slices.Equal(got, want) {
		t.Fatalf("want %v, got %v", want, got)
	}
}
