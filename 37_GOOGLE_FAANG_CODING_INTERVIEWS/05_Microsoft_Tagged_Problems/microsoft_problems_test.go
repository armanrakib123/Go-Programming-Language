package microsofttagged

import (
	"reflect"
	"testing"
)

func TestSpiralOrder(t *testing.T) {
	m := [][]int{
		{1, 2, 3, 4},
		{5, 6, 7, 8},
		{9, 10, 11, 12},
	}
	want := []int{1, 2, 3, 4, 8, 12, 11, 10, 9, 5, 6, 7}
	if got := SpiralOrder(m); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestCopyRandomList(t *testing.T) {
	n1 := &RandomNode{Val: 7}
	n2 := &RandomNode{Val: 13}
	n3 := &RandomNode{Val: 11}
	n1.Next = n2
	n2.Next = n3
	n2.Random = n1
	n3.Random = n2

	cp := CopyRandomList(n1)
	if cp == n1 || cp.Val != 7 || cp.Next.Val != 13 || cp.Next.Random != cp {
		t.Fatal("deep copy failed")
	}
	if n1.Next != n2 {
		t.Fatal("original list was mutated")
	}
}

func TestCodec(t *testing.T) {
	root := &TreeNode{
		Val:  1,
		Left: &TreeNode{Val: 2},
		Right: &TreeNode{
			Val:   3,
			Left:  &TreeNode{Val: 4},
			Right: &TreeNode{Val: 5},
		},
	}
	c := NewCodec()
	s := c.Serialize(root)
	decoded := c.Deserialize(s)
	if decoded.Val != 1 || decoded.Left.Val != 2 || decoded.Right.Left.Val != 4 || decoded.Right.Right.Val != 5 {
		t.Fatalf("deserialize mismatch: %s", s)
	}
	if c.Deserialize(c.Serialize(nil)) != nil {
		t.Fatal("nil tree mismatch")
	}
}

func TestSearchRotated(t *testing.T) {
	nums := []int{4, 5, 6, 7, 0, 1, 2}
	if got := SearchRotated(nums, 0); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
	if got := SearchRotated(nums, 3); got != -1 {
		t.Fatalf("got %d, want -1", got)
	}
}
