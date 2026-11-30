# আইসোলেশন লেভেল (`Transaction Isolation Levels`)

একাধিক ট্রানজ্যাকশন পাশাপাশি চললে কনকারেন্সি বনাম কনসিস্টেন্সির মধ্যে ট্রেড-অফ তৈরি হয়। SQL স্ট্যান্ডার্ড ৪টি `Isolation Level` সংজ্ঞায়িত করে।

---

## ১. কনকারেন্সি অ্যানোমালি (`Concurrency Anomalies`)

1. **Dirty Read:** একটি ট্রানজ্যাকশন অন্য একটি **আন-কমিটেড** ট্রানজ্যাকশনের পরিবর্তিত ডেটা পড়ে ফেলে (যা পরে Rollback হতে পারে)।
2. **Non-Repeatable Read:** একই ট্রানজ্যাকশনের ভেতর একটি রো দুবার পড়লে দুই রকম মান পাওয়া যায় (মাঝখানে অন্য কেউ `UPDATE` + `COMMIT` করেছে)।
3. **Phantom Read:** একই ট্রানজ্যাকশনের ভেতর একটি `WHERE` কন্ডিশন দিয়ে দুবার `SELECT` করলে দ্বিতীয়বার নতুন রো পাওয়া যায় (মাঝখানে অন্য কেউ `INSERT`/`DELETE` + `COMMIT` করেছে)।
4. **Lost Update:** দুটি ট্রানজ্যাকশন একই মান পড়ে, নিজ নিজ হিসাব করে আপডেট করে—ফলে একজনের আপডেট হারিয়ে যায়।
5. **Write Skew:** দুটি ট্রানজ্যাকশন ডিসজয়েন্ট রো আপডেট করে কিন্তু সম্মিলিতভাবে কোনো ইনভ্যারিয়েন্ট ভাঙে (যেমন: অন-কল ডাক্তার দুজনই লিভ নিয়ে নিলো, অন্তত ১ জন থাকার নিয়ম ছিল)।

---

## ২. ৪টি SQL স্ট্যান্ডার্ড আইসোলেশন লেভেল

| Isolation Level | Dirty Read | Non-Repeatable Read | Phantom Read | Write Skew | পারফরম্যান্স |
| :--- | :---: | :---: | :---: | :---: | :--- |
| `READ UNCOMMITTED` | সম্ভব | সম্ভব | সম্ভব | সম্ভব | সর্বোচ্চ (খুবই ঝুঁকিপূর্ণ) |
| `READ COMMITTED` | প্রতিরোধিত | সম্ভব | সম্ভব | সম্ভব | ভালো (PostgreSQL ডিফল্ট) |
| `REPEATABLE READ` | প্রতিরোধিত | প্রতিরোধিত | প্রতিরোধিত (PG-তে) / সম্ভব (স্ট্যান্ডার্ড) | সম্ভব (Snapshot) | মাঝারি (MySQL InnoDB ডিফল্ট) |
| `SERIALIZABLE` | প্রতিরোধিত | প্রতিরোধিত | প্রতিরোধিত | প্রতিরোধিত | সর্বনিম্ন (Retry লজিক লাগে) |

---

## ৩. PostgreSQL বনাম MySQL InnoDB-তে গুরুত্বপূর্ণ পার্থক্য

- **PostgreSQL:**
  - `READ UNCOMMITTED` বাস্তবে `READ COMMITTED`-এর মতোই আচরণ করে (Dirty Read কখনোই হয় না)।
  - `REPEATABLE READ` আসলে **Snapshot Isolation** দেয়—তাই Phantom Read-ও হয় না, তবে **Write Skew** হতে পারে।
  - `SERIALIZABLE` ব্যবহার করে **SSI (Serializable Snapshot Isolation)**, যা কোনো গ্লোবাল লক ছাড়াই সিরিয়ালাইজেবিলিটি নিশ্চিত করে; তবে কনফ্লিক্ট হলে `SQLSTATE 40001` (`serialization_failure`) এরর দেয়—অ্যাপ্লিকেশনকে রিট্রাই করতে হয়।
- **MySQL InnoDB:**
  - ডিফল্ট হলো `REPEATABLE READ`।
  - Phantom Read ঠেকাতে InnoDB **Next-Key Locks** (Record Lock + Gap Lock) ব্যবহার করে।

---

## ৪. Go-তে আইসোলেশন লেভেল সেট করা ও Serialization Retry

```go
tx, err := db.BeginTx(ctx, &sql.TxOptions{
	Isolation: sql.LevelRepeatableRead,
	ReadOnly:  true, // ডাটাবেজ ইঞ্জিন রিড-অনলি অপ্টিমাইজেশন করতে পারে
})
```

### FAANG টিপ: Serialization Failure হলে Retry Loop
`sql.LevelSerializable` ব্যবহার করলে কনকারেন্ট কনফ্লিক্টে ডাটাবেজ ট্রানজ্যাকশন অ্যাবর্ট করে। Go সার্ভিসে `40001` (Postgres) বা `1213` (MySQL deadlock) এরর পেলে **Exponential Backoff with Jitter** দিয়ে ৩–৫ বার রিট্রাই করা স্ট্যান্ডার্ড প্র্যাকটিস।

---

## ৫. কোনটি কখন ব্যবহার করবেন?

- **সাধারণ CRUD / Analytics ড্যাশবোর্ড:** `READ COMMITTED`
- **রিপোর্ট জেনারেশন যেখানে পুরো রিপোর্টে ডেটা স্থির থাকতে হবে:** `REPEATABLE READ` (`ReadOnly: true`)
- **ব্যাংকিং লেজার, ইনভেন্টরি বুকিং, ডাবল-স্পেন্ডিং প্রতিরোধ:** `SERIALIZABLE` অথবা `READ COMMITTED` + `SELECT ... FOR UPDATE` (Pessimistic Locking) অথবা `version` কলাম (Optimistic Locking)।
