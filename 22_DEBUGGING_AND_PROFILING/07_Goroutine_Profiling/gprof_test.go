package goroutineprof

import (
	"strings"
	"testing"
)

func TestCaptureGoroutineSummary(t *testing.T) {
	out := CaptureGoroutineSummary()
	if !strings.Contains(out, "goroutine") {
		t.Fatal("expected goroutine dump")
	}
}
