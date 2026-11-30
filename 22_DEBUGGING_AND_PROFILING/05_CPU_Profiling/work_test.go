package cpuprof

import "testing"

func TestSumSquares(t *testing.T) {
	if SumSquares(3) != 14 {
		t.Fatal("unexpected sum")
	}
}

func BenchmarkSumSquares(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = SumSquares(1000)
	}
}
