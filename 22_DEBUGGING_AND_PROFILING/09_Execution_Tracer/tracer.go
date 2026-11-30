package exectracer

import (
	"bytes"
	"context"
	"runtime/trace"
)

func RunWithTrace(ctx context.Context, fn func(context.Context)) (int, error) {
	var buf bytes.Buffer
	if err := trace.Start(&buf); err != nil {
		return 0, err
	}
	trace.WithRegion(ctx, "critical-work", func() {
		fn(ctx)
	})
	trace.Stop()
	return buf.Len(), nil
}
