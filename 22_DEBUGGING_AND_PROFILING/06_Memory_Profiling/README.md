# Memory Profiling (`-memprofile=mem.prof`, `alloc_space` vs `inuse_space`)

- **`inuse_space`:** মেমরি লিক খুঁজতে দেখুন।
- **`alloc_space`:** GC চাপ কমাতে দেখুন (ক্ষণস্থায়ী অবজেক্ট বারবার অ্যালোকেট হচ্ছে কিনা)।
কমান্ড: `go test -bench=. -benchmem -memprofile=mem.prof ./22_DEBUGGING_AND_PROFILING/06_Memory_Profiling`
টেস্ট রান: `go test -v ./22_DEBUGGING_AND_PROFILING/06_Memory_Profiling`
