# Garbage Collector Tuning (`GOGC` ও `GOMEMLIMIT`)

- Go-এর GC হলো **Concurrent, Tri-Color Mark-and-Sweep** (অতি ক্ষুদ্র Stop-The-World pause, সাধারণত < 0.5ms)।
- **`GOGC=100` (ডিফল্ট):** লাইভ হিপ দ্বিগুণ হলে পরের GC চলবে। `GOGC=200` দিলে GC কম চলবে (CPU কম), RAM বেশি নেবে।
- **`GOMEMLIMIT` (Go 1.19+):** কন্টেইনার OOMKilled ঠেকাতে মেমরি লিমিট (যেমন `256MiB` কন্টেইনারে `GOMEMLIMIT=220MiB`) সেট করলে সফট লিমিটের কাছে পৌঁছলেই GC সক্রিয় হয়!
