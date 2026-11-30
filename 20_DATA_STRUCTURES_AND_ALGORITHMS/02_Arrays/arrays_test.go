package arrays

import (
	"reflect"
	"testing"
)

func TestMaxSubarraySum(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{[]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}, 6},
		{[]int{1}, 1},
		{[]int{-5, -2, -9, -1}, -1}, // সব নেগেটিভ এজ কেস
		{[]int{}, 0},
	}
	for _, tc := range tests {
		if got := MaxSubarraySum(tc.nums); got != tc.want {
			t.Errorf("MaxSubarraySum(%v) = %d, want %d", tc.nums, got, tc.want)
		}
	}
}

func TestSortColors(t *testing.T) {
	nums := []int{2, 0, 2, 1, 1, 0}
	SortColors(nums)
	want := []int{0, 0, 1, 1, 2, 2}
	if !reflect.DeepEqual(nums, want) {
		t.Fatalf("got %v, want %v", nums, want)
	}

	empty := []int{}
	SortColors(empty)
	if len(empty) != 0 {
		t.Fatal("expected empty slice")
	}
}

func TestRotateRight(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5, 6, 7}
	RotateRight(nums, 10) // 10 % 7 = 3
	want := []int{5, 6, 7, 1, 2, 3, 4}
	if !reflect.DeepEqual(nums, want) {
		t.Fatalf("got %v, want %v", nums, want)
	}
}

func TestProductExceptSelf(t *testing.T) {
	if got := ProductExceptSelf([]int{1, 2, 3, 4}); !reflect.DeepEqual(got, []int{24, 12, 8, 6}) {
		t.Fatalf("got %v, want [24 12 8 6]", got)
	}
	if got := ProductExceptSelf([]int{-1, 1, 0, -3, 3}); !reflect.DeepEqual(got, []int{0, 0, 9, 0, 0}) {
		t.Fatalf("got %v, want [0 0 9 0 0]", got)
	}
}

func TestMajorityElement(t *testing.T) {
	if val, ok := MajorityElement([]int{2, 2, 1, 1, 1, 2, 2}); !ok || val != 2 {
		t.Fatalf("got (%d, %v), want (2, true)", val, ok)
	}
	if _, ok := MajorityElement([]int{1, 2, 3}); ok {
		t.Fatal("expected false when no majority exists")
	}
}

func TestNextPermutation(t *testing.T) {
	a := []int{1, 2, 3}
	NextPermutation(a)
	if !reflect.DeepEqual(a, []int{1, 3, 2}) {
		t.Fatalf("got %v, want [1 3 2]", a)
	}
	b := []int{3, 2, 1}
	NextPermutation(b)
	if !reflect.DeepEqual(b, []int{1, 2, 3}) {
		t.Fatalf("got %v, want [1 2 3]", b)
	}
}
