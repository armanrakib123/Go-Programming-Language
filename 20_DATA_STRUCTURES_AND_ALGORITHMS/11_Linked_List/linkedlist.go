package linkedlist

type Node struct {
	Val  int
	Next *Node
}

// ReverseList — O(n) Time, O(1) Space
func ReverseList(head *Node) *Node {
	var prev *Node
	cur := head
	for cur != nil {
		nxt := cur.Next
		cur.Next = prev
		prev = cur
		cur = nxt
	}
	return prev
}

// HasCycle (Floyd's Cycle Detection) — O(n) Time, O(1) Space
func HasCycle(head *Node) bool {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if slow == fast {
			return true
		}
	}
	return false
}

// MergeTwoSortedLists — O(n+m) Time, O(1) Space
func MergeTwoSortedLists(l1, l2 *Node) *Node {
	dummy := &Node{}
	tail := dummy
	for l1 != nil && l2 != nil {
		if l1.Val <= l2.Val {
			tail.Next = l1
			l1 = l1.Next
		} else {
			tail.Next = l2
			l2 = l2.Next
		}
		tail = tail.Next
	}
	if l1 != nil {
		tail.Next = l1
	} else {
		tail.Next = l2
	}
	return dummy.Next
}
