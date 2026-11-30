# ডাটাবেজ ইনডেক্সিং (`Database Indexing`)

ইনডেক্স হলো বইয়ের সূচিপত্রের মতো একটি অতিরিক্ত ডেটা স্ট্রাকচার, যা পুরো টেবিল স্ক্যান (`Full Table Scan`, $O(N)$) না করেই খুব দ্রুত ($O(\log N)$ বা $O(1)$) কাঙ্ক্ষিত রো খুঁজে দেয়। তবে ইনডেক্স রিড দ্রুত করলেও রাইট (`INSERT/UPDATE/DELETE`) কিছুটা ধীর করে এবং অতিরিক্ত ডিস্ক/মেমোরি নেয়।

---

## ১. প্রধান ইনডেক্স ডেটা স্ট্রাকচার

### ১) B+ Tree Index (PostgreSQL/MySQL-এর ডিফল্ট)
- ব্যালেন্সড মাল্টি-ওয়ে সার্চ ট্রি; সব ডেটা পয়েন্টার বা রো থাকে **Leaf Node**-এ, এবং লিফ নোডগুলো ডাবল লিংকড লিস্ট দিয়ে যুক্ত থাকে।
- **শক্তি:** Equality (`=`), Range (`<`, `>`, `BETWEEN`), Sorting (`ORDER BY`), Prefix matching (`LIKE 'abc%'`) সবকিছুর জন্য দারুণ।
- ১ বিলিয়ন রো থাকলেও মাত্র ৩–৪টি ডিস্ক পেজ রিডে ($O(\log_B N)$) রো পাওয়া যায়!

### ২) Hash Index
- `O(1)` ইকুয়ালিটি লুকআপ (`=`)।
- **সীমাবদ্ধতা:** রেঞ্জ কুয়েরি (`>`, `<`) বা `ORDER BY`-এ কাজ করে না।

### ৩) Inverted Index (PostgreSQL `GIN`)
- Full-text search, JSONB কলাম, বা Array কলামের ভেতরে এলিমেন্ট খোঁজার জন্য (`WHERE tags @> ARRAY['go']`)।

### ৪) GiST / Spatial Index (R-Tree)
- জিও-লোকেশন কুয়েরি ("আমার ১ কিমির ভেতরের রেস্টুরেন্টগুলো দেখাও") এবং রেঞ্জ টাইপের জন্য।

### ৫) LSM-Tree (Log-Structured Merge Tree)
- রাইট-হেভি NoSQL (Cassandra, RocksDB, ScyllaDB) ডাটাবেজে ব্যবহার হয়। রাইট প্রথমে মেমোরির `MemTable`-এ যায় এবং WAL-এ লেখা হয়, পরে ব্যাকগ্রাউন্ডে `SSTable`-এ ফ্লাশ ও কম্প্যাক্ট হয়।

---

## ২. Clustered বনাম Non-Clustered (Secondary) Index

| বৈশিষ্ট্য | Clustered Index | Non-Clustered (Secondary) Index |
| :--- | :--- | :--- |
| ডেটা সংরক্ষণ | টেবিলের আসল রো-গুলোই ইনডেক্সের লিফ নোডে সাজানো থাকে | লিফ নোডে থাকে ইনডেক্স কলাম + মূল রো-এর পয়েন্টার (PK বা Tuple ID) |
| সংখ্যা | প্রতি টেবিলে সর্বোচ্চ **১টি** | একটি টেবিলে অনেকগুলো থাকতে পারে |
| উদাহরণ | MySQL InnoDB-এর `PRIMARY KEY` | যেকোনো `CREATE INDEX` (যেমন `idx_email`) |

> **PostgreSQL নোট:** Postgres-এ সব ইনডেক্সই মূলত Non-Clustered (Heap টেবিলে `ctid` নির্দেশ করে)।

---

## ৩. Composite Index ও Leftmost Prefix Rule (খুবই গুরুত্বপূর্ণ!)

ধরুন আপনি ইনডেক্স বানালেন:
```sql
CREATE INDEX idx_orders_user_status_date ON orders (user_id, status, created_at);
```
এই ইনডেক্স কোন কুয়েরিতে কাজ করবে?
- `WHERE user_id = 10` -> **কাজ করবে**
- `WHERE user_id = 10 AND status = 'paid'` -> **কাজ করবে**
- `WHERE user_id = 10 AND created_at > '2026-01-01'` -> **আংশিক কাজ করবে** (`user_id` ব্যবহার হবে, `created_at` ফিল্টার হবে)
- `WHERE status = 'paid'` -> **কাজ করবে না!** (বাম পাশের কলাম `user_id` বাদ পড়েছে)

**Equality Before Range Rule:** Composite index-এ ইকুয়ালিটি কলাম (`=`) আগে রাখুন, তারপর রেঞ্জ কলাম (`>`, `<`, `BETWEEN`)।

---

## ৪. অ্যাডভান্সড ইনডেক্স টেকনিক

### Covering Index (`INCLUDE`)
যদি কুয়েরির প্রয়োজনীয় সব কলাম ইনডেক্সের ভেতরেই থাকে, তবে ডাটাবেজ মূল টেবিল (Heap) না পড়েই উত্তর দিতে পারে—একে **Index-Only Scan** বলে:
```sql
CREATE INDEX idx_users_email_inc ON users (email) INCLUDE (name, role);
-- এখন SELECT name, role FROM users WHERE email = 'a@b.com' টেবিল স্পর্শই করবে না!
```

### Partial Index
শুধু নির্দিষ্ট সাবসেট ডেটার ওপর ইনডেক্স বানালে ইনডেক্সের সাইজ ছোট থাকে এবং রাইট ফাস্ট হয়:
```sql
CREATE INDEX idx_orders_pending ON orders (created_at) WHERE status = 'pending';
```

---

## ৫. কখন ইনডেক্স ব্যবহার হয় না? (Common Pitfalls)
1. ইনডেক্সড কলামে ফাংশন ব্যবহার করলে: `WHERE LOWER(email) = 'a@b.com'` (এর বদলে Expression Index বানান: `CREATE INDEX ON users (LOWER(email))`)।
2. Leading wildcard: `WHERE name LIKE '%rahim'`।
3. ডেটা টাইপ মিসম্যাচ (Implicit Cast): `varchar` কলামে ইন্টেজার পাঠালে।
4. লো কার্ডিনালিটি কলাম (যেমন: `is_active` যেখানে ৯৫% রো `true`)—এখানে Sequential Scan-ই দ্রুততর।
