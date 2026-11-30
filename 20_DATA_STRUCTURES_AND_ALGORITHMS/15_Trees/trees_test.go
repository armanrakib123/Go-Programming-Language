package trees

import "testing"

func TestTrees(t *testing.T) {
	n4 := &TreeNode{Val: 4}
	n5 := &TreeNode{Val: 5}
	n2 := &TreeNode{Val: 2, Left: n4, Right: n5}
	n3 := &TreeNode{Val: 3}
	root := &TreeNode{Val: 1, Left: n2, Right: n3}

	levels := LevelOrder(root)
	if len(levels) != 3 || levels[2][1] != 5 {
		t.Fatalf("unexpected level order: %v", levels)
	}
	if lca := LowestCommonAncestor(root, n4, n5); lca != n2 {
		t.Fatalf("want LCA=2, got %v", lca)
	}
}
