package tracetool

import "testing"

func TestParallelWork(t *testing.T) {
	if ParallelWork(4) != 12 {
		t.Fatal("unexpected sum")
	}
}
