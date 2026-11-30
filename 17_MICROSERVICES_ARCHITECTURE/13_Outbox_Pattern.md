# Transactional Outbox Pattern (Dual-Write সমস্যা সমাধান)

**সমস্যা (Dual Write Bug):** আপনি DB-তে Order সেভ করলেন, কিন্তু Kafka-তে `OrderCreated` ইভেন্ট পাঠানোর ঠিক আগে সার্ভার ক্র্যাশ করল—ফলে ডেটা অসামঞ্জস্যপূর্ণ হয়ে গেল!

**সমাধান (Outbox Pattern):**
1. একই লোকাল DB ট্রানজ্যাকশনের ভেতর `orders` টেবিলে অর্ডার লিখুন **এবং** `outbox_events` টেবিলে ইভেন্ট লিখুন (`COMMIT`)।
2. আলাদা Relay Worker (বা Debezium CDC) `outbox_events` পড়ে Kafka-তে পাঠিয়ে `published = true` মার্ক করবে!
- এতে **Guaranteed At-Least-Once Event Publishing** নিশ্চিত হয়।
