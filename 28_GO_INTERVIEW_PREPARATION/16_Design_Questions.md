# Go Design Questions (আর্কিটেকচার প্রশ্ন)

1. একটি **In-Memory Thread-Safe Rate Limiter** ডিজাইন করুন (`Token Bucket` বা `Sliding Window`, সাথে পুরোনো IP ক্লিনআপ যেন মেমরি লিক না হয়)।
2. একটি **Graceful Worker Pool** ডিজাইন করুন যা `context.Context` cancel হলে চলমান কাজ শেষ করে বন্ধ হয়।
3. একটি **Concurrent Web Crawler** ডিজাইন করুন (Duplicate URL এড়ানো + Max Concurrency + Depth Limit)।
