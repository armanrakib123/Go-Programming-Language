# SQLC (`sqlc.dev`) — Compile-Time Type-Safe SQL Code Generator (FAANG-পছন্দ!)

ORM-এর বদলে আপনি সরাসরি বিশুদ্ধ SQL লিখবেন, আর `sqlc generate` সেই SQL যাচাই করে শূন্য-ওভারহেড Go কোড তৈরি করে দেবে!
```sql
-- name: GetOrderByID :one
SELECT id, user_id, total_cents FROM orders WHERE id = $1 LIMIT 1;
```
**কেন Google/FAANG ইঞ্জিনিয়াররা SQLC পছন্দ করেন?**
- কম্পাইল টাইমেই SQL সিনট্যাক্স ও কলাম টাইপ ভুল ধরা পড়ে।
- Zero reflection overhead (`database/sql` বা `pgx`-এর পূর্ণ স্পিড)।
টেস্ট রান: `go test -v ./15_DATABASE_ENGINEERING/15_SQLC`
