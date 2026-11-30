# Cloud Deployment Checklist (Go Production Launch)

1. `CGO_ENABLED=0` স্ট্যাটিক বাইনারি + Distroless non-root container।
2. Graceful Shutdown (`SIGTERM` হ্যান্ডলিং + K8s `terminationGracePeriodSeconds: 30`)।
3. `GOMEMLIMIT` সেট করা + Readiness/Liveness probes।
4. Structured JSON logs -> stdout, Metrics -> Prometheus `/metrics`, Traces -> OTLP Collector।
