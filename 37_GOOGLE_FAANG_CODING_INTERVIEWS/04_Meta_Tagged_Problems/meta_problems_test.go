package metatagged

import (
	"reflect"
	"testing"
)

func TestValidPalindrome(t *testing.T) {
	if !ValidPalindrome("aba") || !ValidPalindrome("abca") || ValidPalindrome("abc") {
		t.Fatal("ValidPalindrome failed")
	}
}

func TestLowestCommonAncestor(t *testing.T) {
	n4 := &TreeNode{Val: 4}
	n5 := &TreeNode{Val: 5, Left: &TreeNode{Val: 6}, Right: &TreeNode{Val: 2, Left: &TreeNode{Val: 7}, Right: n4}}
	n1 := &TreeNode{Val: 1, Left: &TreeNode{Val: 0}, Right: &TreeNode{Val: 8}}
	root := &TreeNode{Val: 3, Left: n5, Right: n1}

	if got := LowestCommonAncestor(root, n5, n1); got != root {
		t.Fatalf("got %v, want 3", got)
	}
	if got := LowestCommonAncestor(root, n5, n4); got != n5 {
		t.Fatalf("got %v, want 5", got)
	}
}

func TestSubarraySum(t *testing.T) {
	if got := SubarraySum([]int{1, 1, 1}, 2); got != 2 {
		t.Fatalf("got %d, want 2", got)
	}
	if got := SubarraySum([]int{1, -1, 0}, 0); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
}

func TestVerticalOrder(t *testing.T) {
	root := &TreeNode{
		Val:  3,
		Left: &TreeNode{Val: 9},
		Right: &TreeNode{
			Val:   20,
			Left:  &TreeNode{Val: 15},
			Right: &TreeNode{Val: 7},
		},
	}
	want := [][]int{{9}, {3, 15}, {20}, {7}}
	got := VerticalOrder(root)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestMinRemoveToMakeValid(t *testing.T) {
	if got := MinRemoveToMakeValid("lee(t(c)o)de)"); got != "lee(t(c)o)de" {
		t.Fatalf("got %q", got)
	}
	if got := MinRemoveToMakeValid("))(("); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}
