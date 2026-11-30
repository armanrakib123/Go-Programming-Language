package hashing

import (
	"reflect"
	"sort"
	"testing"
)

func TestTwoSum(t *testing.T) {
	if got := TwoSum([]int{2, 7, 11, 15}, 9); !reflect.DeepEqual(got, []int{0, 1}) {
		t.Fatalf("got %v, want [0 1]", got)
	}
	if got := TwoSum([]int{1, 2, 3}, 10); got != nil {
		t.Fatalf("expected nil, got %v", got)
	}
}

func TestLongestConsecutive(t *testing.T) {
	if got := LongestConsecutive([]int{100, 4, 200, 1, 3, 2}); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
	if got := LongestConsecutive(nil); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}

func TestSubarraySumEqualsK(t *testing.T) {
	if got := SubarraySumEqualsK([]int{1, 1, 1}, 2); got != 2 {
		t.Fatalf("got %d, want 2", got)
	}
	if got := SubarraySumEqualsK([]int{1, -1, 0}, 0); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
}

func TestTopKFrequent(t *testing.T) {
	got := TopKFrequent([]int{1, 1, 1, 2, 2, 3}, 2)
	sort.Ints(got)
	if !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("got %v, want [1 2]", got)
	}
}

func TestCustomHashMap(t *testing.T) {
	m := NewHashMap(4)
	for i := 0; i < 50; i++ {
		m.Put(i, i*10)
	}
	for i := 0; i < 50; i++ {
		v, ok := m.Get(i)
		if !ok || v != i*10 {
			t.Fatalf("key %d: got (%d, %v)", i, v, ok)
		}
	}
	m.Delete(10)
	if _, ok := m.Get(10); ok {
		t.Fatal("expected key 10 to be deleted")
	}
	m.Put(10, 999)
	if v, ok := m.Get(10); !ok || v != 999 {
		t.Fatalf("expected (999, true), got (%d, %v)", v, ok)
	}
}
