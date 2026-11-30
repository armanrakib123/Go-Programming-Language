package twopointers

import (
	"reflect"
	"testing"
)

func TestTwoSumSorted(t *testing.T) {
	i, j, ok := TwoSumSorted([]int{2, 7, 11, 15}, 9)
	if !ok || i != 0 || j != 1 {
		t.Fatalf("got (%d, %d, %v), want (0, 1, true)", i, j, ok)
	}
	if _, _, ok := TwoSumSorted([]int{1, 2}, 10); ok {
		t.Fatal("expected false")
	}
}

func TestThreeSum(t *testing.T) {
	got := ThreeSum([]int{-1, 0, 1, 2, -1, -4})
	want := [][]int{{-1, -1, 2}, {-1, 0, 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := ThreeSum([]int{0, 1, 1}); len(got) != 0 {
		t.Fatalf("expected empty, got %v", got)
	}
}

func TestMaxArea(t *testing.T) {
	if got := MaxArea([]int{1, 8, 6, 2, 5, 4, 8, 3, 7}); got != 49 {
		t.Fatalf("got %d, want 49", got)
	}
}

func TestTrapRainWater(t *testing.T) {
	if got := TrapRainWater([]int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}); got != 6 {
		t.Fatalf("got %d, want 6", got)
	}
	if got := TrapRainWater([]int{4, 2, 0, 3, 2, 5}); got != 9 {
		t.Fatalf("got %d, want 9", got)
	}
	if got := TrapRainWater([]int{1, 2}); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}

func TestRemoveDuplicates(t *testing.T) {
	nums := []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}
	k := RemoveDuplicates(nums)
	if k != 5 || !reflect.DeepEqual(nums[:k], []int{0, 1, 2, 3, 4}) {
		t.Fatalf("got k=%d, slice=%v", k, nums[:k])
	}
}

func TestIsValidPalindrome(t *testing.T) {
	if !IsValidPalindrome("A man, a plan, a canal: Panama") {
		t.Fatal("expected true")
	}
	if IsValidPalindrome("race a car") {
		t.Fatal("expected false")
	}
}
