# কুয়েরি অপ্টিমাইজেশন (`Query Optimization`)

একটি স্লো কুয়েরি পুরো মাইক্রোসার্ভিসকে ডাউন করে দিতে পারে—কারণ স্লো কুয়েরি ডাটাবেজের কানেকশন পুল দখল করে রাখে এবং ক্যাসকেডিং ফেইলিউর ঘটায়।

---

## ১. `EXPLAIN ANALYZE` পড়া ও বোঝা

`EXPLAIN` শুধু প্ল্যান দেখায়; `EXPLAIN (ANALYZE, BUFFERS)` কুয়েরি সত্যিকার অর্থে চালিয়ে আসল সময় এবং কতগুলো মেমোরি/ডিস্ক ব্লক পড়া হয়েছে তা দেখায়।

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT o.id, o.total_amount
FROM orders o
WHERE o.user_id = 42 AND o.created_at >= '2026-01-01'
ORDER BY o.created_at DESC
LIMIT 20;
```

### আউটপুটে যা খুঁজবেন:
- **`Seq Scan` (Sequential Scan):** বড় টেবিলে পুরো টেবিল স্ক্যান হচ্ছে—ইনডেক্স মিসিং বা অকার্যকর!
- **`Index Scan` / `Index Only Scan`:** ভালো সাইন!
- **Estimated rows বনাম Actual rows:** অনেক বেশি পার্থক্য থাকলে বুঝবেন টেবিলের স্ট্যাটিস্টিকস পুরনো—`ANALYZE table_name;` চালান।
- **`Buffers: shared hit=X read=Y`:** `hit` মানে RAM ক্যাশ থেকে পাওয়া, `read` মানে ডিস্ক I/O (স্লো)।

---

## ২. N+1 Query Problem এবং সমাধান

সবচেয়ে সাধারণ পারফরম্যান্স বাগ!

```go
// খারাপ (N+1): ১টি কুয়েরিতে ১০০ জন ইউজার আনল, তারপর লুপে ১০০টি আলাদা কুয়েরি চালাল!
users := getUsers(ctx, db) // 1 query
for _, u := range users {
    orders := getOrdersByUser(ctx, db, u.ID) // N queries!
}
```

### সমাধান:
1. **`JOIN`** ব্যবহার করে ১টি কুয়েরিতে আনা।
2. **Batch `IN` / `ANY($1)` কুয়েরি:** আগে সব `userIDs` সংগ্রহ করে ১টি কুয়েরিতে সব অর্ডার আনা:
   ```sql
   SELECT * FROM orders WHERE user_id = ANY($1);
   ```
   তারপর Go কোডে `map[int64][]Order` দিয়ে গ্রুপ করা।

---

## ৩. Pagination: `OFFSET` বনাম Keyset (Cursor) Pagination

### `OFFSET` Pagination কেন খারাপ?
```sql
SELECT * FROM posts ORDER BY id DESC LIMIT 20 OFFSET 100000;
```
ডাটাবেজকে প্রথমে **১,০০,০২০টি রো** স্ক্যান করে প্রথম ১,০০,০০০টি ফেলে দিয়ে শেষ ২০টি দিতে হয়! পেজ যত গভীরে যাবে, কুয়েরি তত ধীর হবে।

### Keyset (Cursor) Pagination (FAANG স্ট্যান্ডার্ড):
```sql
SELECT * FROM posts
WHERE id < $last_seen_id
ORDER BY id DESC
LIMIT 20;
```
এটি `B+ Tree` ইনডেক্স দিয়ে সরাসরি $O(\log N)$-এ পরের ২০টি রো আনে—পেজ ১ হোক বা পেজ ১,০০,০০০!

---

## ৪. কুয়েরি অপ্টিমাইজেশন চেকলিস্ট

1. **`SELECT *` বাদ দিন:** নেটওয়ার্ক ব্যান্ডউইথ ও মেমোরি বাঁচায় এবং `Covering Index` কাজে লাগায়।
2. **অপ্রয়োজনীয় `DISTINCT` বা `ORDER BY` বাদ দিন:** সর্টিং ব্যয়বহুল ($O(N \log N)$); ইনডেক্স অর্ডারে থাকলে ডাটাবেজ ফ্রি-তে সর্টেড আউটপুট দেয়।
3. **`COUNT(*)` বনাম অস্তিত্ব যাচাই:** কোনো রো আছে কি না দেখতে `COUNT(*) > 0` না লিখে `SELECT EXISTS(SELECT 1 FROM ...)` লিখুন (প্রথম ম্যাচ পেলেই থেমে যায়)।
4. **বাল্ক অপারেশন (`Batch Insert/Update`):** ১,০০০ বার `INSERT` না চালিয়ে মাল্টি-ভ্যালু `INSERT` বা Postgres `COPY` প্রোটোকল ব্যবহার করুন।
5. **Slow Query Log মনিটর করুন:** PostgreSQL-এ `pg_stat_statements` এবং `log_min_duration_statement = 200` (২০০ms-এর বেশি হলে লগ) অন রাখুন।
