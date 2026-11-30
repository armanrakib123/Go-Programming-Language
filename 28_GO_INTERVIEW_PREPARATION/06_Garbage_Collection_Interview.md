# Garbage Collection Interview Questions

1. **প্রশ্ন:** Go GC কোন অ্যালগরিদম ব্যবহার করে?  
   **উত্তর:** Concurrent, Non-generational, Non-compacting **Tri-Color Mark-and-Sweep** (Hybrid Write Barrier সহ)।
2. **প্রশ্ন:** `GOGC` ও `GOMEMLIMIT` কীভাবে কাজ করে?  
   **উত্তর:** `GOGC=100` মানে লাইভ ডেটার ১০০% নতুন অ্যালোকেশন হলে পরের GC; `GOMEMLIMIT` কন্টেইনার OOM ঠেকাতে সফট মেমরি সীমা ঠিক করে।
3. **প্রশ্ন:** GC চাপ কমানোর ৩টি উপায়?  
   **উত্তর:** (১) Stack-এ রাখা (Escape কমানো), (২) Slice/Map preallocate, (৩) `sync.Pool` ব্যবহার।
