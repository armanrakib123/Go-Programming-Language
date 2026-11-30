package asynclogger

import "testing"

func TestAsyncLoggerFlush(t *testing.T) {
	l := New(8)
	l.Info("boot")
	l.Info("ready")
	flushed := l.Close()
	if len(flushed) != 2 || flushed[1] != "ready" {
		t.Fatalf("unexpected logs: %v", flushed)
	}
}
