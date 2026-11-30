package exectracer

import (
	"context"
	"testing"
)

func TestRunWithTrace(t *testing.T) {
	n, err := RunWithTrace(context.Background(), func(context.Context) {})
	if err != nil || n == 0 {
		t.Fatalf("expected non-empty trace, n=%d err=%v", n, err)
	}
}
