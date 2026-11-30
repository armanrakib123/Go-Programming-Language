package recursion

import (
	"reflect"
	"testing"
)

func TestFastPowMod(t *testing.T) {
	if got := FastPowMod(2, 10, 1000); got != 24 {
		t.Fatalf("got %d, want 24", got)
	}
	if got := FastPowMod(3, 0, 7); got != 1 {
		t.Fatalf("got %d, want 1", got)
	}
}

func TestTowerOfHanoi(t *testing.T) {
	moves := TowerOfHanoi(3, "A", "C", "B")
	if len(moves) != 7 {
		t.Fatalf("expected 7 moves for n=3, got %d", len(moves))
	}
	if len(TowerOfHanoi(0, "A", "C", "B")) != 0 {
		t.Fatal("expected 0 moves for n=0")
	}
}

func TestSubsets(t *testing.T) {
	got := Subsets([]int{1, 2, 3})
	if len(got) != 8 {
		t.Fatalf("expected 8 subsets, got %d", len(got))
	}
	if gotEmpty := Subsets(nil); len(gotEmpty) != 1 || len(gotEmpty[0]) != 0 {
		t.Fatalf("expected [[]], got %v", gotEmpty)
	}
}

func TestJosephus(t *testing.T) {
	// 5 জন, k=2 -> 0-indexed উত্তর 2 (1-indexed এ 3)
	if got := Josephus(5, 2); got != 2 {
		t.Fatalf("got %d, want 2", got)
	}
}

func TestReverseSliceRecursive(t *testing.T) {
	s := []int{1, 2, 3, 4}
	ReverseSliceRecursive(&s)
	if !reflect.DeepEqual(s, []int{4, 3, 2, 1}) {
		t.Fatalf("got %v, want [4 3 2 1]", s)
	}
}
