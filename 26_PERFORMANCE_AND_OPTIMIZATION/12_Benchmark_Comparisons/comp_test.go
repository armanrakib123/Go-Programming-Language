package benchcomp

import "testing"

func TestBuildSliceEqual(t *testing.T) {
	if len(BuildSliceNaive(100)) != len(BuildSlicePrealloc(100)) {
		t.Fatal("length mismatch")
	}
}

func BenchmarkBuildSliceNaive(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = BuildSliceNaive(1000)
	}
}

func BenchmarkBuildSlicePrealloc(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = BuildSlicePrealloc(1000)
	}
}
