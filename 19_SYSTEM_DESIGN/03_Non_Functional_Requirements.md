# Non-Functional Requirements (সিস্টেম কতটা ভালোভাবে কাজ করবে?)

1. **Scale (QPS & Storage):** ১০ মিলিয়ন DAU -> ~১,০০০ Read QPS, ১০০ Write QPS (Peak = ৩x)।
2. **Latency:** p99 < 50ms (Read), < 200ms (Write)।
3. **Availability vs Consistency:** পেমেন্ট/ব্যাংকিং হলে **Strong Consistency**, সোশ্যাল ফিড হলে **High Availability**।
4. **Durability:** একবার write ACK করলে ডেটা হারাবে না (Multi-AZ replication)।
