# Advanced Concurrency (`singleflight` প্যাটার্ন, Semaphore, Lock-Free Ring)

**Singleflight (Google/Groupcache):** একই key-এর জন্য একই মুহূর্তে ১০০০ রিকোয়েস্ট এলে ফাংশনটি কেবল **১ বার** চালাবে ও সবাইকে সেই একই রেজাল্ট শেয়ার করবে!
টেস্ট রান: `go test -v ./27_ADVANCED_GO/11_Advanced_Concurrency`
