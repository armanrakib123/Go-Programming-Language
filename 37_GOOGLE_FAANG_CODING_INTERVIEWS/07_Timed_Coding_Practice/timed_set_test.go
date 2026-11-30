package timedpractice

import "testing"

func TestFindPeakElement(t *testing.T) {
	idx := FindPeakElement([]int{1, 2, 1, 3, 5, 6, 4})
	if idx != 1 && idx != 5 {
		t.Fatalf("invalid peak index: %d", idx)
	}
}
