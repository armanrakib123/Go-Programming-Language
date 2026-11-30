# Service Resilience — প্রোডাকশনে টিকে থাকার ৬টি ঢাল

1. **Timeouts:** প্রতিটি নেটওয়ার্ক কলে strict deadline (`context.WithTimeout`)।
2. **Retries + Jitter + Retry Budget:** কেবল transient ত্রুটিতে, এবং মোট ট্রাফিকের ১০-২০%-এর বেশি retry নয়!
3. **Circuit Breaker:** নষ্ট ডাউনস্ট্রিম থেকে নিজেকে ও ডাউনস্ট্রিমকে বাঁচানো।
4. **Bulkhead Pattern:** গুরুত্বপূর্ণ ও কম গুরুত্বপূর্ণ কলের জন্য আলাদা worker pool / connection pool রাখা, যাতে একটি ডাউন হলে সব আটকে না যায়।
5. **Rate Limiting & Load Shedding:** ক্ষমতার বাইরে লোড এলে `429` / `503` দিয়ে আগেভাগেই ড্রপ করা।
6. **Graceful Degradation:** Recommendation সার্ভিস ডাউন হলে এরর না দেখিয়ে static/cached fallback দেখানো!
