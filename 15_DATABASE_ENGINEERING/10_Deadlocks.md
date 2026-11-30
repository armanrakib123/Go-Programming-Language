# ডেডলক (`Database Deadlocks`)

দুই বা ততোধিক ট্রানজ্যাকশন যখন একে অপরের ধরে রাখা লকের জন্য অনির্দিষ্টকাল অপেক্ষা করে, তখন তাকে **Deadlock** বলে।

```mermaid
sequenceDiagram
    participant T1 as Transaction 1
    participant T2 as Transaction 2
    Note over T1: Lock Row A
    Note over T2: Lock Row B
    T1->>T2: Wait for Lock on Row B
    T2->>T1: Wait for Lock on Row A
    Note over T1,T2: DEADLOCK! DB aborts one victim tx
```

---

## ১. ডেডলক হওয়ার ৪টি শর্ত (Coffman Conditions)
1. **Mutual Exclusion:** রিসোর্স (Row Lock) একসাথে একজনই ধরে রাখতে পারে।
2. **Hold and Wait:** একটি লক ধরে রেখে আরেকটির জন্য অপেক্ষা।
3. **No Preemption:** জোর করে অন্যের লক কেড়ে নেওয়া যায় না।
4. **Circular Wait:** $T_1 \to T_2 \to T_1$ চক্রাকার অপেক্ষা।

---

## ২. বাস্তব উদাহরণ (Account Transfer Deadlock)

ধরুন:
- `T1`: User 1 থেকে User 2-এ টাকা পাঠাচ্ছে (`UPDATE accounts WHERE id = 1` -> তারপর `id = 2`)।
- `T2`: User 2 থেকে User 1-এ টাকা পাঠাচ্ছে (`UPDATE accounts WHERE id = 2` -> তারপর `id = 1`)।

একই মুহূর্তে `T1` লক করল `id=1` এবং `T2` লক করল `id=2`। এরপর দুজনই একে অপরের লকের জন্য আটকে যাবে!

---

## ৩. ডেডলক প্রতিরোধের কৌশল (`Prevention & Mitigation`)

### কৌশল ১: Consistent Lock Ordering (সবচেয়ে কার্যকর)
সবসময় **একই ক্রমে** (যেমন: ছোট `id` আগে, বড় `id` পরে) রো লক করুন:
```go
firstID, secondID := fromID, toID
if firstID > secondID {
    firstID, secondID = toID, fromID
}
// প্রথমে firstID লক করুন, তারপর secondID -> Circular Wait অসম্ভব!
```

### কৌশল ২: ছোট ও দ্রুত ট্রানজ্যাকশন রাখা
- ট্রানজ্যাকশনের ভেতর কখনোই এক্সটার্নাল HTTP কল, gRPC কল বা ইমেইল পাঠানো করবেন না।
- লক হোল্ডিং টাইম যত কম হবে, ডেডলকের সম্ভাবনা তত কমবে।

### কৌশল ৩: `NOWAIT` বা `SKIP LOCKED` ব্যবহার
- `SELECT * FROM jobs WHERE status = 'pending' FOR UPDATE SKIP LOCKED LIMIT 10;`
- জব কিউ ওয়ার্কারদের মধ্যে লক কনটেনশন ও ডেডলক দূর করতে `SKIP LOCKED` হলো ইন্ডাস্ট্রি স্ট্যান্ডার্ড।

### কৌশল ৪: Lock Timeout সেট করা
- PostgreSQL: `SET lock_timeout = '2s';`
- MySQL: `SET innodb_lock_wait_timeout = 2;`

### কৌশল ৫: অ্যাপ্লিকেশন লেভেলে Retry
ডাটাবেজের Deadlock Detector (Wait-For Graph-এ সাইকেল খুঁজে) কম খরচের ট্রানজ্যাকশনটিকে ভিকটিম বানিয়ে `ROLLBACK` করে দেয় (`Postgres 40P01`, `MySQL 1213`)। Go সার্ভিসে এই এরর ধরলে নিরাপদে রিট্রাই করুন।

---

## ৪. Go-তে Deadlock-Free Batch Lock প্যাটার্ন

```go
// একাধিক একাউন্ট আপডেট করতে হলে slice sort করে SELECT ... FOR UPDATE চালান
sort.Slice(accountIDs, func(i, j int) bool { return accountIDs[i] < accountIDs[j] })
// PostgreSQL: SELECT id, balance FROM accounts WHERE id = ANY($1) ORDER BY id FOR UPDATE
```
`ORDER BY id FOR UPDATE` নিশ্চিত করে যে ডাটাবেজ সবসময় একই ক্রমে রো লক করবে।
