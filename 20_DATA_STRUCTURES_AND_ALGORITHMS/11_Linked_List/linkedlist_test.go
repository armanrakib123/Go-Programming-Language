package linkedlist

import "testing"

func TestLinkedListOps(t *testing.T) {
	n3 := &Node{Val: 3}
	n2 := &Node{Val: 2, Next: n3}
	n1 := &Node{Val: 1, Next: n2}
	rev := ReverseList(n1)
	if rev.Val != 3 || rev.Next.Val != 2 || rev.Next.Next.Val != 1 {
		t.Fatal("reverse failed")
	}
	if HasCycle(rev) {
		t.Fatal("expected no cycle")
	}
	n1.Next = rev
	if !HasCycle(rev) {
		t.Fatal("expected cycle")
	}
}
