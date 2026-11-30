package slidingwindow

import (
	"reflect"
	"testing"
)

func TestMaxSumSubarrayK(t *testing.T) {
	sum, ok := MaxSumSubarrayK([]int{2, 1, 5, 1, 3, 2}, 3)
	if !ok || sum != 9 {
		t.Fatalf("got (%d, %v), want (9, true)", sum, ok)
	}
	if _, ok := MaxSumSubarrayK([]int{1, 2}, 5); ok {
		t.Fatal("expected false when k > len(nums)")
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
	}
	for _, tc := range tests {
		if got := LengthOfLongestSubstring(tc.s); got != tc.want {
			t.Errorf("LengthOfLongestSubstring(%q) = %d, want %d", tc.s, got, tc.want)
		}
	}
}

func TestMinWindowSubstring(t *testing.T) {
	if got := MinWindowSubstring("ADOBECODEBANC", "ABC"); got != "BANC" {
		t.Fatalf("got %q, want BANC", got)
	}
	if got := MinWindowSubstring("a", "aa"); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestCharacterReplacement(t *testing.T) {
	if got := CharacterReplacement("AABABBA", 1); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
}

func TestMaxSlidingWindow(t *testing.T) {
	got := MaxSlidingWindow([]int{1, 3, -1, -3, 5, 3, 6, 7}, 3)
	want := []int{3, 3, 5, 5, 6, 7}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
