# CQRS (Command Query Responsibility Segregation)

**মূল ধারণা:** সিস্টেমে **Write (Command)** এবং **Read (Query)** মডেল আলাদা করা!
- Write মডেল normalize করা PostgreSQL-এ থাকতে পারে (ACID গ্যারান্টি)।
- Read মডেল denormalize হয়ে Elasticsearch বা Redis-এ প্রজেক্ট হয় (উচ্চ গতিতে search/feed দেখানোর জন্য)।
- **ট্রেড-অফ:** Eventual consistency—write করার কয়েক মিলিসেকেন্ড পর read মডেলে ডেটা পৌঁছায়।
