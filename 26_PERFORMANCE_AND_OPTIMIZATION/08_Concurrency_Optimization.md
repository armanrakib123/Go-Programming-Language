# Concurrency Optimization — Lock Contention ও False Sharing কমানো

1. **Sharded Locks:** একটি গ্লোবাল ম্যাপের বদলে ৩২ বা ৬৪টি শার্ডে `RWMutex` ভাগ করুন।
2. **Atomic Counters:** কেবল কাউন্টার/ফ্ল্যাগের জন্য `Mutex`-এর বদলে `sync/atomic` ব্যবহার করুন।
3. **False Sharing প্রতিরোধ:** একাধিক CPU কোর একসাথে পাশাপাশি থাকা ২টি atomic কাউন্টার আপডেট করলে একই ৬৪-বাইট Cache Line invalid হয়! সমাধান: মাঝে `[56]byte` (বা `cpu.CacheLinePad`) padding দেওয়া।
