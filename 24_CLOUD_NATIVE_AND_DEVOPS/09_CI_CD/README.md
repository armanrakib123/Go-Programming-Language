# CI/CD Strategy — Blue-Green, Canary ও Trunk-Based Development

1. **CI:** Lint -> Unit Tests (`-race`) -> Build Artifact -> Vulnerability Scan (`govulncheck` / Trivy) -> Push Signed Container Image।
2. **CD:** Staging Deploy -> Smoke Tests -> **Canary Rollout** (5% -> 25% -> 100% traffic, error-rate > 1% হলে Auto Rollback!)।
