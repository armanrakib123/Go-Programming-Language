package goroutineprof

import (
	"bytes"
	"runtime/pprof"
)

func CaptureGoroutineSummary() string {
	var buf bytes.Buffer
	_ = pprof.Lookup("goroutine").WriteTo(&buf, 1)
	return buf.String()
}
