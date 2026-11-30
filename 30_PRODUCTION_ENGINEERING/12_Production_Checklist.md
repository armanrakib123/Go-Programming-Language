# Production Readiness Checklist (Google SRE Launch Review)

- [ ] Graceful Shutdown (`SIGTERM`) ও Shutdown timeout (< K8s `terminationGracePeriodSeconds`)।
- [ ] সব HTTP/DB/RPC কলে `context.Context` timeout সেট করা।
- [ ] `GOMEMLIMIT` + Resource Requests/Limits কনফিগার করা।
- [ ] `/livez`, `/readyz`, এবং `/metrics` (Prometheus) চালু।
- [ ] Structured JSON logging (কোনো secret লিক ছাড়া!)।
- [ ] `go test -race ./...` এবং `govulncheck ./...` পাস করা।
- [ ] SLO, Error Budget Alerts এবং Incident Runbook প্রস্তুত।
