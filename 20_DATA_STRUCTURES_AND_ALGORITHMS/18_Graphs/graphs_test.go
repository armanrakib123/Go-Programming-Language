package graphs

import "testing"

func TestIsBipartite(t *testing.T) {
	evenCycle := [][]int{{1, 3}, {0, 2}, {1, 3}, {0, 2}}
	oddCycle := [][]int{{1, 2}, {0, 2}, {0, 1}}
	if !IsBipartite(evenCycle) || IsBipartite(oddCycle) {
		t.Fatal("bipartite check failed")
	}
}
