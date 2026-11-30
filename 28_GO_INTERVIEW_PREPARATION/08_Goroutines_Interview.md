# Goroutines Interview Questions

1. **প্রশ্ন:** একটি Goroutine কত মেমরি নেয় ও OS Thread-এর চেয়ে কেন সস্তা?  
   **উত্তর:** শুরুতে ~২ KB স্ট্যাক (OS থ্রেড ১-৮ MB); context switch ইউজার-স্পেসে Go রানটাইমে হয় (কোনো kernel syscall লাগে না)।
2. **প্রশ্ন:** Tight infinite loop (`for {}`) চালালে কি অন্য goroutine আটকে যায়?  
   **উত্তর:** Go 1.14+ এ Asynchronous Preemption থাকায় `sysmon` ১০ms পরপর দীর্ঘ goroutine-কে preempt করে।
3. **প্রশ্ন:** Goroutine leak কীভাবে ঘটে?  
   **উত্তর:** Unbuffered বা পূর্ণ চ্যানেলে কেউ রিসিভ/সেন্ড না করলে চিরতরে ব্লক হয়ে থাকে; সমাধান: `context.Context` + `select`।
