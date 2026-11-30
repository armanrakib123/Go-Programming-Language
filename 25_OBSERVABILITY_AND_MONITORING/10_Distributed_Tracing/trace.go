package disttracing

import (
	"context"
	"net/http"
)

type key int

const traceKey key = 1

func WithTraceID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, traceKey, id)
}

func TraceID(ctx context.Context) string {
	id, _ := ctx.Value(traceKey).(string)
	return id
}

func TraceMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tid := r.Header.Get("X-Trace-ID")
		if tid == "" {
			tid = "generated-trace-id"
		}
		w.Header().Set("X-Trace-ID", tid)
		next.ServeHTTP(w, r.WithContext(WithTraceID(r.Context(), tid)))
	})
}
