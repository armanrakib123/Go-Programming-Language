package complexity

import "testing"

func TestConstantAccess(t *testing.T) {
	nums := []int{10, 20, 30}
	if v, ok := ConstantAccess(nums, 1); !ok || v != 20 {
		t.Fatalf("expected (20, true), got (%d, %v)", v, ok)
	}
	if _, ok := ConstantAccess(nums, -1); ok {
		t.Fatal("expected false for negative index")
	}
	if _, ok := ConstantAccess(nil, 0); ok {
		t.Fatal("expected false for empty slice")
	}
}

func TestBinarySearch(t *testing.T) {
	nums := []int{1, 3, 5, 7, 9, 11}
	if idx := BinarySearch(nums, 7); idx != 3 {
		t.Fatalf("expected index 3, got %d", idx)
	}
	if idx := BinarySearch(nums, 4); idx != -1 {
		t.Fatalf("expected -1, got %d", idx)
	}
	if idx := BinarySearch([]int{}, 1); idx != -1 {
		t.Fatalf("expected -1 for empty slice, got %d", idx)
	}
}

func TestHasPairWithSum(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		want   bool
	}{
		{[]int{2, 7, 11, 15}, 9, true},
		{[]int{-3, 4, 3, 90}, 0, true},
		{[]int{1, 2, 3}, 7, false},
		{[]int{5}, 10, false},
		{nil, 0, false},
	}

	for _, tc := range tests {
		if got := HasPairWithSumNaive(tc.nums, tc.target); got != tc.want {
			t.Errorf("Naive(%v, %d) = %v, want %v", tc.nums, tc.target, got, tc.want)
		}
		if got := HasPairWithSumOptimal(tc.nums, tc.target); got != tc.want {
			t.Errorf("Optimal(%v, %d) = %v, want %v", tc.nums, tc.target, got, tc.want)
		}
	}
}

func TestFibonacci(t *testing.T) {
	expected := []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34}
	for i, want := range expected {
		if got := FibonacciNaive(i); got != want {
			t.Errorf("FibonacciNaive(%d) = %d, want %d", i, got, want)
		}
		if got := FibonacciLinear(i); got != want {
			t.Errorf("FibonacciLinear(%d) = %d, want %d", i, got, want)
		}
	}
}

func TestBuildString(t *testing.T) {
	s1 := BuildStringNaive(5)
	s2 := BuildStringOptimal(5)
	if s1 != "aaaaa" || s2 != "aaaaa" {
		t.Fatalf("unexpected strings: %q, %q", s1, s2)
	}
	if BuildStringOptimal(0) != "" {
		t.Fatal("expected empty string for n=0")
	}
}

func BenchmarkBuildStringNaive(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = BuildStringNaive(500)
	}
}

func BenchmarkBuildStringOptimal(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = BuildStringOptimal(500)
	}
}
