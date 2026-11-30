# Latency Optimization (p99 কমানোর কৌশল)

- **Hedged Requests:** পড়া-ভিত্তিক রিড কলের উত্তর `p95` সময়ের মধ্যে না এলে দ্বিতীয় রেপ্লিকায় ব্যাকআপ রিকোয়েস্ট পাঠানো।
- **Pre-warming & Caching:** হট ডেটা লোকাল ইন-মেমরি + Redis-এ রাখা।
- **Avoid N+1 Queries:** ব্যাচিং (`WHERE id = ANY($1)`) ও DataLoader প্যাটার্ন।
