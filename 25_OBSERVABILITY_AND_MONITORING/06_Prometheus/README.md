# Prometheus Metrics (`Counter`, `Gauge`, `Histogram`)

- **Counter:** কেবল বাড়ে (`http_requests_total`) — Rate বের করতে `rate(http_requests_total[5m])`।
- **Gauge:** বাড়ে ও কমে (`active_goroutines`, `queue_depth`)।
- **Histogram:** Latency bucket মাপে — `histogram_quantile(0.99, ...)` দিয়ে **p99 latency** বের করা যায়!
**সতর্কতা:** হাই-কার্ডিনালিটি লেবেল (`user_id`, `request_id`) কখনো Prometheus label-এ দেবেন না, নইলে Prometheus-এর RAM ক্র্যাশ করবে!
টেস্ট রান: `go test -v ./25_OBSERVABILITY_AND_MONITORING/06_Prometheus`
