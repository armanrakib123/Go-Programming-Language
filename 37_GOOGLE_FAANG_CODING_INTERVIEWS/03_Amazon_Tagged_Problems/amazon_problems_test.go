package amazontagged

import (
	"reflect"
	"sort"
	"testing"
)

func TestOrangesRotting(t *testing.T) {
	grid := [][]int{{2, 1, 1}, {1, 1, 0}, {0, 1, 1}}
	if got := OrangesRotting(grid); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
	impossible := [][]int{{2, 1, 1}, {0, 1, 1}, {1, 0, 1}}
	if got := OrangesRotting(impossible); got != -1 {
		t.Fatalf("got %d, want -1", got)
	}
}

func TestTopKFrequent(t *testing.T) {
	got := TopKFrequent([]int{1, 1, 1, 2, 2, 3}, 2)
	sort.Ints(got)
	if !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("got %v, want [1 2]", got)
	}
}

func TestNumIslands(t *testing.T) {
	grid := [][]byte{
		[]byte("11000"),
		[]byte("11000"),
		[]byte("00100"),
		[]byte("00011"),
	}
	if got := NumIslands(grid); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
}

func TestReorderLogFiles(t *testing.T) {
	logs := []string{"dig1 8 1 5 1", "let1 art can", "dig2 3 6", "let2 own kit dig", "let3 art zero"}
	want := []string{"let1 art can", "let3 art zero", "let2 own kit dig", "dig1 8 1 5 1", "dig2 3 6"}
	got := ReorderLogFiles(logs)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestMergeKLists(t *testing.T) {
	l1 := &ListNode{1, &ListNode{4, &ListNode{5, nil}}}
	l2 := &ListNode{1, &ListNode{3, &ListNode{4, nil}}}
	l3 := &ListNode{2, &ListNode{6, nil}}
	merged := MergeKLists([]*ListNode{l1, l2, l3})

	var got []int
	for cur := merged; cur != nil; cur = cur.Next {
		got = append(got, cur.Val)
	}
	want := []int{1, 1, 2, 3, 4, 4, 5, 6}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestCanFinish(t *testing.T) {
	if !CanFinish(2, [][]int{{1, 0}}) {
		t.Fatal("expected true")
	}
	if CanFinish(2, [][]int{{1, 0}, {0, 1}}) {
		t.Fatal("expected false for cycle")
	}
}
