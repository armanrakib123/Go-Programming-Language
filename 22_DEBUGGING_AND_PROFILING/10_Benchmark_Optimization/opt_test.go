package benchopt

import "testing"

func TestCSVFastEqual(t *testing.T) {
	in := []int{1, 22, 333}
	if IntsToCSVNaive(in) != IntsToCSVFast(in) {
		t.Fatal("mismatch")
	}
}
