package leetcode

import (
	"reflect"
	"testing"
)

func TestTwoSumSorted(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		want   []int
	}{
		{[]int{2, 7, 11, 15}, 9, []int{0, 1}},
		{[]int{2, 3, 4}, 6, []int{0, 2}},
		{[]int{1, 2, 3}, 10, nil},
	}
	for _, tc := range tests {
		got := TwoSumSorted(tc.nums, tc.target)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("TwoSumSorted(%v, %d) = %v, want %v", tc.nums, tc.target, got, tc.want)
		}
	}
}

func TestLengthOfLongestSubstring(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{"abcabcbb", 3},
		{"bbbbb", 1},
		{"pwwkew", 3},
		{"", 0},
		{"dvdf", 3},
	}
	for _, tc := range tests {
		if got := LengthOfLongestSubstring(tc.s); got != tc.want {
			t.Errorf("LengthOfLongestSubstring(%q) = %d, want %d", tc.s, got, tc.want)
		}
	}
}

func TestDailyTemperatures(t *testing.T) {
	temps := []int{73, 74, 75, 71, 69, 72, 76, 73}
	want := []int{1, 1, 4, 2, 1, 1, 0, 0}
	got := DailyTemperatures(temps)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestFindKthLargest(t *testing.T) {
	nums := []int{3, 2, 3, 1, 2, 4, 5, 5, 6}
	if got := FindKthLargest(nums, 4); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
}

func TestSubsets(t *testing.T) {
	got := Subsets([]int{1, 2, 3})
	if len(got) != 8 {
		t.Fatalf("expected 8 subsets, got %d (%v)", len(got), got)
	}
}

func TestCoinChange(t *testing.T) {
	if got := CoinChange([]int{1, 2, 5}, 11); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
	if got := CoinChange([]int{2}, 3); got != -1 {
		t.Fatalf("got %d, want -1", got)
	}
	if got := CoinChange([]int{1}, 0); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}
