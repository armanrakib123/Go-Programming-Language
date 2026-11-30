# Go Security Best Practices — প্রোডাকশন সিকিউরিটি চেকলিস্ট

1. **Vulnerability Scanning:** `govulncheck ./...` (অফিশিয়াল Go সিকিউরিটি স্ক্যানার—কেবল প্রকৃতপক্ষে কল করা দুর্বল ফাংশন রিপোর্ট করে!)।
2. **Input Size & Timeouts:** `http.MaxBytesReader` ও `http.Server` timeouts সেট করুন।
3. **SSRF প্রতিরোধ:** ইউজারের দেওয়া URL-এ সার্ভিস থেকে `http.Get` করার আগে private IP range (`127.0.0.0/8`, `169.254.169.254` cloud metadata!) ব্লক করুন।
4. **Least Privilege Container:** `scratch` বা `distroless` বেস ইমেজে `USER nonroot` হিসেবে বাইনারি চালান।
5. **OWASP Top 10** (Broken Access Control, Injection, Crypto Failures) প্রতিটি PR রিভিউতে চেক করুন।
