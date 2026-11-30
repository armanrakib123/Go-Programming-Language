# Kubernetes (K8s) — Deployment, Liveness/Readiness Probes ও HPA

- **Liveness Probe (`/livez`):** প্রসেস জমে গেলে পড রিস্টার্ট করে।
- **Readiness Probe (`/readyz`):** DB রেডি না হলে ট্রাফিক পাঠানো বন্ধ রাখে (Zero-downtime rolling update!)।
- **Resource Requests & Limits:** CPU throttling ও OOMKilled এড়াতে সতর্কভাবে সেট করুন (`GOMEMLIMIT` = Memory Limit-এর ৮০–৯০%!)।
