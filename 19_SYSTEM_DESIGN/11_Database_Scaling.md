# Database Scaling — Read Replicas, Sharding, CQRS ও Connection Pooling

1. **Indexing & Query Tuning** (প্রথম ও সস্তা ধাপ)।
2. **Read Replicas:** Read-heavy অ্যাপের জন্য (Replication lag মাথায় রাখুন)।
3. **Vertical Partitioning:** বড় BLOB/JSON কলাম আলাদা টেবিলে সরানো।
4. **Horizontal Sharding:** ডেটা একাধিক DB ইনস্ট্যান্সে ভাগ করা (Consistent Hashing / Shard Key নির্বাচন অত্যন্ত গুরুত্বপূর্ণ)।
5. **Connection Pooling (PgBouncer / RDS Proxy):** ১০০০ মাইক্রোসার্ভিস পড থাকলে সরাসরি Postgres-এ ১০,০০০ কানেকশন না খুলে PgBouncer-এ মাল্টিপ্লেক্স করা।
