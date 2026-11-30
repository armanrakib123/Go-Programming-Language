package promdemo

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

// MetricsExporter Prometheus টেক্সট এক্সপোজিশন ফরম্যাটে মেট্রিক্স দেয়।
type MetricsExporter struct {
	RequestsTotal atomic.Int64
	InFlight      atomic.Int64
}

func (m *MetricsExporter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = fmt.Fprintf(w, "# TYPE http_requests_total counter\nhttp_requests_total %d\n# TYPE http_inflight gauge\nhttp_inflight %d\n",
		m.RequestsTotal.Load(), m.InFlight.Load())
}
