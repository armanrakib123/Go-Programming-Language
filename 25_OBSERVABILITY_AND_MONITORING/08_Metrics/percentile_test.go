package metricsdemo

import "testing"

func TestP99(t *testing.T) {
	vals := make([]float64, 100)
	for i := range vals {
		vals[i] = float64(i + 1)
	}
	if p := P99(vals); p < 98 {
		t.Fatalf("unexpected p99: %v", p)
	}
}
