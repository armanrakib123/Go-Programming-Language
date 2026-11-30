# Context Interview Questions

1. **প্রশ্ন:** `context.Background()` বনাম `context.TODO()`?  
   **উত্তর:** দুটোই খালি রুট কনটেক্সট; রুট/main-এ `Background()`, আর কোথা থেকে context আসবে এখনো ঠিক না হলে `TODO()`।
2. **প্রশ্ন:** `WithCancelCause` (Go 1.20+) এর সুবিধা?  
   **উত্তর:** কেন ক্যানসেল হলো (`context.Cause(ctx)`) তার আসল কাস্টম error রিজন পাওয়া যায়!
3. **প্রশ্ন:** `defer cancel()` কেন সবসময় কল করতে হয়?  
   **উত্তর:** টাইমার ও প্যারেন্ট-চাইল্ড রেফারেন্স মেমরি লিক ঠেকাতে।
