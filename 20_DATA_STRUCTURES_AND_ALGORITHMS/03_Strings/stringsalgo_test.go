package stringsalgo

import (
	"reflect"
	"testing"
)

func TestPatternSearch(t *testing.T) {
	tests := []struct {
		text, pattern string
		want          []int
	}{
		{"ababcabcabababd", "ababd", []int{10}},
		{"aaaaa", "aa", []int{0, 1, 2, 3}},
		{"hello", "world", nil},
		{"abc", "", nil},
		{"ab", "abcd", nil},
	}
	for _, tc := range tests {
		if got := KMPSearch(tc.text, tc.pattern); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("KMP(%q, %q) = %v, want %v", tc.text, tc.pattern, got, tc.want)
		}
		if got := RabinKarpSearch(tc.text, tc.pattern); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("RabinKarp(%q, %q) = %v, want %v", tc.text, tc.pattern, got, tc.want)
		}
	}
}

func TestLongestPalindromicSubstring(t *testing.T) {
	got := LongestPalindromicSubstring("babad")
	if got != "bab" && got != "aba" {
		t.Fatalf("unexpected palindrome: %q", got)
	}
	if got := LongestPalindromicSubstring("cbbd"); got != "bb" {
		t.Fatalf("got %q, want bb", got)
	}
	if got := LongestPalindromicSubstring(""); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestGroupAnagrams(t *testing.T) {
	groups := GroupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"})
	if len(groups) != 3 {
		t.Fatalf("expected 3 anagram groups, got %d", len(groups))
	}
}

func TestLongestCommonPrefix(t *testing.T) {
	if got := LongestCommonPrefix([]string{"flower", "flow", "flight"}); got != "fl" {
		t.Fatalf("got %q, want fl", got)
	}
	if got := LongestCommonPrefix([]string{"dog", "racecar", "car"}); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestCompressString(t *testing.T) {
	if got := CompressString("aabcccccaaa"); got != "a2b1c5a3" {
		t.Fatalf("got %q, want a2b1c5a3", got)
	}
	if got := CompressString("abc"); got != "abc" {
		t.Fatalf("got %q, want abc", got)
	}
}
