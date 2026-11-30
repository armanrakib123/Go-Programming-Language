# Caching Strategies — Cache-Aside, Write-Through, Write-Back ও বিপদসমূহ

1. **Cache-Aside (Lazy Loading — সবচেয়ে প্রচলিত):** Read-এ Cache Miss হলে DB থেকে পড়ে Cache-এ বসানো।
2. **Write-Through:** Write করার সময় আগে Cache ও DB দুটোতেই লেখা।
3. **Write-Behind (Write-Back):** শুধু Cache-এ লিখে পরে async-এ DB-তে flush করা (Write-heavy, কিন্তু ডেটা লস রিস্ক থাকে)।
4. **৩টি বড় ক্যাশ বিপদ:**
   - **Cache Penetration:** অস্তিত্বহীন ID রিকোয়েস্ট -> সমাধান: **Bloom Filter** বা খালি `null` শর্ট TTL-এ ক্যাশ করা।
   - **Cache Avalanche:** সব ক্যাশ একসাথে Expire -> সমাধান: TTL-এ Random Jitter।
   - **Cache Breakdown (Hot Key):** জনপ্রিয় key expire হওয়ামাত্র হাজারো কল DB-তে -> সমাধান: **`singleflight.Group`**!
