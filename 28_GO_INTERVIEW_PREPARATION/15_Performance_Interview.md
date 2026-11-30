# Performance Interview Questions

1. **প্রশ্ন:** কোনো Go সার্ভিস হঠাৎ প্রচুর RAM খাচ্ছে—কীভাবে ডিবাগ করবেন?  
   **উত্তর:** `pprof` heap profile (`inuse_space`) + `/debug/pprof/goroutine?debug=2` দিয়ে goroutine leak বা slice memory retention (`s[:10]` ধরে রাখা) খুঁজব।
2. **প্রশ্ন:** `sync.Pool` কীভাবে কাজ করে ও কখন ব্যবহার করবেন?  
   **উত্তর:** GC সাইকেলের মাঝে অস্থায়ী অবজেক্ট রিইউজ করে allocation কমায়; তবে মনে রাখবেন GC চললে পুলের অবজেক্ট মুছে যেতে পারে (তাই state/connection রাখতে `sync.Pool` ব্যবহার করবেন না)।
