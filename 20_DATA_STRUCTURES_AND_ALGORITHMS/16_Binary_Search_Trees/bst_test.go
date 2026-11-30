package bst

import "testing"

func TestBST(t *testing.T) {
	valid := &TreeNode{Val: 5, Left: &TreeNode{Val: 3}, Right: &TreeNode{Val: 7}}
	if !IsValidBST(valid) || KthSmallest(valid, 2) != 5 {
		t.Fatal("valid BST test failed")
	}
	invalid := &TreeNode{Val: 5, Left: &TreeNode{Val: 3}, Right: &TreeNode{Val: 7, Left: &TreeNode{Val: 4}}}
	if IsValidBST(invalid) {
		t.Fatal("expected invalid BST (4 in right subtree of 5)")
	}
}
