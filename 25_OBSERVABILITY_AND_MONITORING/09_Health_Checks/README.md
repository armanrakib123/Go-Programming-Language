# Health Checks (`/livez` vs `/readyz`)

- **Liveness (`/livez`):** কেবল অ্যাপ প্রসেস বেঁচে আছে কিনা (DB চেক করবেন না—নাহলে DB সাময়িক ধীর হলে K8s সব Pod রিস্টার্ট করে সিস্টেম ভেঙে দেবে!)।
- **Readiness (`/readyz`):** নির্ভরশীল DB/Redis রেডি আছে কিনা—না থাকলে Load Balancer এই Pod-এ নতুন ট্রাফিক পাঠানো বন্ধ করবে।
টেস্ট রান: `go test -v ./25_OBSERVABILITY_AND_MONITORING/09_Health_Checks`
