package monotonicstack

import (
	"slices"
	"testing"
)

func TestMonotonicStack(t *testing.T) {
	got := DailyTemperatures([]int{73, 74, 75, 71, 69, 72, 76, 73})
	want := []int{1, 1, 4, 2, 1, 1, 0, 0}
	if !slices.Equal(got, want) {
		t.Fatalf("want %v, got %v", want, got)
	}
	if LargestRectangleArea([]int{2, 1, 5, 6, 2, 3}) != 10 {
		t.Fatal("histogram area failed")
	}
}
