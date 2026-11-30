# Throughput Optimization (RPS বাড়ানো)

- **Batching:** DB ইনসার্ট বা Kafka প্রোডিউস একটার পর একটা না করে ১০০টি একসাথে ব্যাচ করা।
- **Worker Pools + Bounded Queues:** Context switching কমানো।
- **Fast Serialization:** JSON-এর বদলে ইন্টারনাল সার্ভিসে Protobuf ব্যবহার করা।
