package benchtesting

import "testing"

var benchSink string

func TestConcatEqual(t *testing.T) {
	in := []string{"a", "b", "c"}
	if JoinPlus(in) != JoinBuilder(in) {
		t.Fatal("mismatch")
	}
}

func BenchmarkJoinBuilder(b *testing.B) {
	parts := []string{"go", "faang", "perf", "test", "scale"}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchSink = JoinBuilder(parts)
	}
}
