//go:build ignore

package main

// ============================================================================
// বিষয়: Generic Binary Search Tree (`BST[T cmp.Ordered]`)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 08_GENERICS_AND_ADVANCED_TYPES/11_Generic_Tree.go
// ============================================================================

import (
	"cmp"
	"fmt"
)

type TreeNode[T cmp.Ordered] struct {
	Val         T
	Left, Right *TreeNode[T]
}

func Insert[T cmp.Ordered](root *TreeNode[T], val T) *TreeNode[T] {
	if root == nil {
		return &TreeNode[T]{Val: val}
	}
	if val < root.Val {
		root.Left = Insert(root.Left, val)
	} else if val > root.Val {
		root.Right = Insert(root.Right, val)
	}
	return root
}

func Inorder[T cmp.Ordered](root *TreeNode[T], out *[]T) {
	if root == nil {
		return
	}
	Inorder(root.Left, out)
	*out = append(*out, root.Val)
	Inorder(root.Right, out)
}

func main() {
	var root *TreeNode[int]
	for _, v := range []int{50, 30, 70, 20, 40, 60, 80} {
		root = Insert(root, v)
	}
	var sorted []int
	Inorder(root, &sorted)
	fmt.Println("BST Inorder (সর্টেড):", sorted)
}
