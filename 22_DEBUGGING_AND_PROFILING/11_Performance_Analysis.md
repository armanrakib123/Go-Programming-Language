# Performance Analysis — USE / RED Method ও Bottleneck নির্ণয়

1. **আগে পরিমাপ করুন, অনুমান নয়!** ("Premature optimization is the root of all evil.")
2. **CPU-bound vs Memory-bound vs I/O-bound:**
   - **CPU-bound:** `cpu.prof` দেখুন (JSON parsing, regex, crypto, tight loops)।
   - **Memory/GC-bound:** `mem.prof` (`alloc_space` vs `inuse_space`) দেখুন; হিপ অ্যালোকেশন কমাতে `sync.Pool` ও preallocation করুন।
   - **Lock/Goroutine-bound:** `block` ও `mutex` profile দেখুন; বড় `Mutex` ভেঙে sharded locks বা `atomic` ব্যবহার করুন।
   - **I/O-bound:** `go tool trace` ও OpenTelemetry span দিয়ে DB/Network অপেক্ষা দেখুন।
