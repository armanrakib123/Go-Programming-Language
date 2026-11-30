# Concurrency Interview Questions

1. **প্রশ্ন:** Concurrency ও Parallelism-এর পার্থক্য (Rob Pike)?  
   **উত্তর:** Concurrency হলো অনেক কাজের গঠন (dealing with lots of things at once); Parallelism হলো একসাথে অনেক কাজ চালানো (doing lots of things at once)।
2. **প্রশ্ন:** Go Memory Model-এ Happens-Before গ্যারান্টি কারা দেয়?  
   **উত্তর:** Goroutine launch (`go f()`), Unbuffered/Buffered Channel send/receive ও `close(ch)`, `sync.Mutex` Unlock -> Lock, এবং `sync.Once`।
