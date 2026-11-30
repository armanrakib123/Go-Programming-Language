package sorting

import (
	"reflect"
	"testing"
)

func TestSortingAlgorithms(t *testing.T) {
	input := []int{5, -2, 9, 1, 5, 0, -7, 3}
	want := []int{-7, -2, 0, 1, 3, 5, 5, 9}

	if got := MergeSort(input); !reflect.DeepEqual(got, want) {
		t.Errorf("MergeSort = %v, want %v", got, want)
	}

	q := append([]int(nil), input...)
	QuickSort(q)
	if !reflect.DeepEqual(q, want) {
		t.Errorf("QuickSort = %v, want %v", q, want)
	}

	h := append([]int(nil), input...)
	HeapSort(h)
	if !reflect.DeepEqual(h, want) {
		t.Errorf("HeapSort = %v, want %v", h, want)
	}

	if got := CountingSort(input); !reflect.DeepEqual(got, want) {
		t.Errorf("CountingSort = %v, want %v", got, want)
	}
}

func TestKthLargest(t *testing.T) {
	nums := []int{3, 2, 1, 5, 6, 4}
	if v, ok := KthLargest(nums, 2); !ok || v != 5 {
		t.Fatalf("got (%d, %v), want (5, true)", v, ok)
	}
	if _, ok := KthLargest(nums, 10); ok {
		t.Fatal("expected false for out-of-range k")
	}
}

func TestCountInversions(t *testing.T) {
	if got := CountInversions([]int{2, 4, 1, 3, 5}); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
	if got := CountInversions([]int{5, 4, 3, 2, 1}); got != 10 {
		t.Fatalf("got %d, want 10", got)
	}
	if got := CountInversions([]int{1, 2, 3}); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}
