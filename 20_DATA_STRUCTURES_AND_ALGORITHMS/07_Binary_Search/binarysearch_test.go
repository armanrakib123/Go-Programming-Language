package binarysearch

import "testing"

func TestSearchAndBounds(t *testing.T) {
	nums := []int{1, 2, 2, 2, 4, 7}
	if got := Search(nums, 4); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
	if got := LowerBound(nums, 2); got != 1 {
		t.Fatalf("LowerBound(2) = %d, want 1", got)
	}
	if got := UpperBound(nums, 2); got != 4 {
		t.Fatalf("UpperBound(2) = %d, want 4", got)
	}
	if got := LowerBound(nums, 99); got != len(nums) {
		t.Fatalf("LowerBound(99) = %d, want %d", got, len(nums))
	}
}

func TestRotatedSearch(t *testing.T) {
	nums := []int{4, 5, 6, 7, 0, 1, 2}
	if got := SearchRotated(nums, 0); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
	if got := SearchRotated(nums, 3); got != -1 {
		t.Fatalf("got %d, want -1", got)
	}
	if minVal, ok := FindMinRotated(nums); !ok || minVal != 0 {
		t.Fatalf("got (%d, %v), want (0, true)", minVal, ok)
	}
}

func TestMinEatingSpeed(t *testing.T) {
	if got := MinEatingSpeed([]int{3, 6, 7, 11}, 8); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
	if got := MinEatingSpeed([]int{30, 11, 23, 4, 20}, 5); got != 30 {
		t.Fatalf("got %d, want 30", got)
	}
}

func TestFindMedianSortedArrays(t *testing.T) {
	if got := FindMedianSortedArrays([]int{1, 3}, []int{2}); got != 2.0 {
		t.Fatalf("got %v, want 2.0", got)
	}
	if got := FindMedianSortedArrays([]int{1, 2}, []int{3, 4}); got != 2.5 {
		t.Fatalf("got %v, want 2.5", got)
	}
	if got := FindMedianSortedArrays(nil, []int{5}); got != 5.0 {
		t.Fatalf("got %v, want 5.0", got)
	}
}
