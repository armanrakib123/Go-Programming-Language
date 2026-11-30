# ডাটাবেজ ডিজাইন (`Database Design & Data Modeling`)

ভালো ডাটাবেজ ডিজাইন স্কেলেবল সিস্টেমের ভিত্তি। শুরুতে ভুল স্কিমা ডিজাইন করলে ট্রাফিক বাড়ার পর মাইগ্রেশন করা অত্যন্ত ব্যয়বহুল হয়ে পড়ে।

---

## ১. Normalization (`1NF`, `2NF`, `3NF`, `BCNF`)

ডেটা ডুপ্লিকেশন (Redundancy) ও আপডেট অ্যানোমালি দূর করার প্রক্রিয়াই Normalization।

1. **1NF (First Normal Form):** প্রতিটি সেলে একক (Atomic) মান থাকবে; কোনো রিপিটিং গ্রুপ বা কমা-সেপারেটেড লিস্ট থাকবে না।
2. **2NF:** `1NF` মানতে হবে + কোনো নন-কী কলাম কম্পোজিট প্রাইমারি কী-এর আংশিক অংশের ওপর নির্ভর করবে না (Partial Dependency নেই)।
3. **3NF:** `2NF` মানতে হবে + কোনো নন-কী কলাম অন্য নন-কী কলামের ওপর নির্ভর করবে না (No Transitive Dependency: `A -> B -> C` হওয়া যাবে না)।
4. **BCNF:** প্রতিটি ডিটারমিন্যান্টই একটি ক্যান্ডিডেট কী।

---

## ২. কখন Denormalization করবেন?

FAANG সিস্টেমে **Read-Heavy** ওয়ার্কলোডে `JOIN` কমানোর জন্য সচেতনভাবে Denormalization করা হয়:
- অর্ডার টেবিলে শুধু `product_id` না রেখে অর্ডারের মুহূর্তের `unit_price_snapshot` রেখে দেওয়া (ইতিহাস অক্ষুণ্ণ রাখতে ও দ্রুত রিডের জন্য)।
- ইউজারের পোস্ট কাউন্ট বা কমেন্ট কাউন্ট আলাদা `likes_count` কলামে রাখা (প্রতিবার `COUNT(*)` না চালানোর জন্য)।

---

## ৩. Primary Key নির্বাচন: `BIGSERIAL/IDENTITY` বনাম `UUIDv4` বনাম `UUIDv7`

| কী ধরন | সুবিধা | অসুবিধা |
| :--- | :--- | :--- |
| `BIGINT` (`IDENTITY`) | মাত্র ৮ বাইট, সিকোয়েনশিয়াল (B+ Tree পাতা পূর্ণ থাকে) | আইডি অনুমানযোগ্য (Enumeration attack), শার্টিং-এ কো-অর্ডিনেশন লাগে |
| `UUIDv4` (Random) | ক্লায়েন্ট-সাইডে তৈরি করা যায়, অনুমান অসম্ভব | ১৬ বাইট, র‍্যান্ডম হওয়ায় **B+ Tree Page Fragmentation** ও ক্যাশ মিস ঘটায়! |
| `UUIDv7` / `ULID` / `Snowflake` | **Time-ordered** + গ্লোবালি ইউনিক! B+ Tree ফ্রেন্ডলি + শার্ডেবল | ১৬ বাইট (অথবা Snowflake ৮ বাইট) |

> **প্রোডাকশন টিপ:** ডিস্ট্রিবিউটেড সিস্টেমে `UUIDv4`-এর বদলে **UUIDv7** (বা `Snowflake ID`) ব্যবহার করলে ইনডেক্স ইনসার্ট পারফরম্যান্স নাটকীয়ভাবে ভালো থাকে।

---

## ৪. সম্পর্ক মডেলিং (`Relationships`)

1. **One-to-One (`1:1`):** `users` ও `user_profiles` (একই PK বা `UNIQUE FK`)।
2. **One-to-Many (`1:N`):** `users` -> `orders` (`orders` টেবিলে `user_id` FK + অবশ্যই ইনডেক্স!)।
   - *গুরুত্বপূর্ণ:* PostgreSQL অটোমেটিক `FOREIGN KEY` কলামে ইনডেক্স বানায় না! তাই `user_id`-তে ম্যানুয়ালি ইনডেক্স বানাতে হবে।
3. **Many-to-Many (`M:N`):** `students` <-> `courses` -> মাঝখানে `enrollments(student_id, course_id)` জংশন টেবিল।

---

## ৫. গুরুত্বপূর্ণ প্রোডাকশন ডিজাইন প্যাটার্ন

- **টাকা/ব্যালেন্স:** কখনোই `FLOAT` বা `DOUBLE` ব্যবহার করবেন না! **সবসময় `BIGINT` (পয়সা/সেন্টে)** অথবা `NUMERIC(19, 4)` ব্যবহার করুন।
- **সময়:** সবসময় `TIMESTAMPTZ` (UTC-তে সংরক্ষণ) ব্যবহার করুন।
- **Soft Delete:** `deleted_at TIMESTAMPTZ NULL` ব্যবহার করলে ইউনিক ইনডেক্সে `WHERE deleted_at IS NULL` (Partial Unique Index) দিতে ভুলবেন না!
- **Audit Trail & Optimistic Locking:** `created_at`, `updated_at`, এবং `version INT NOT NULL DEFAULT 1` কলাম রাখুন।
