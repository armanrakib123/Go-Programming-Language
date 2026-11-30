# NoSQL Engineering — কখন SQL আর কখন NoSQL?

| ধরন | উদাহরণ | সেরা ব্যবহার | ট্রেড-অফ |
| :--- | :--- | :--- | :--- |
| Key-Value | Redis, DynamoDB | Cache, Session, Rate Limiter, Leaderboard | জটিল JOIN নেই |
| Document | MongoDB, Firestore | প্রোডাক্ট ক্যাটালগ, ডাইনামিক স্কিমা | Cross-document রিলেশন দুর্বল |
| Wide-Column | Cassandra, Bigtable | Time-series, IoT, Write-heavy লগ | Query pattern আগেই ঠিক করতে হয় |
| Graph | Neo4j | সোশ্যাল নেটওয়ার্ক, Fraud ring detection | Sharding জটিল |
টেস্ট রান: `go test -v ./15_DATABASE_ENGINEERING/17_NoSQL`
