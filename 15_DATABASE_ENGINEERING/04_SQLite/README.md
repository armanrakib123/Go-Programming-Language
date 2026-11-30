# SQLite প্রোডাকশন ইঞ্জিনিয়ারিং ও Go

**SQLite** হলো বিশ্বের সবচেয়ে বেশি ব্যবহৃত এমবেডেড, সার্ভারলেস, সিঙ্গেল-ফাইল SQL ডাটাবেজ। আধুনিক সময়ে (যেমন Litestream, Turso/libSQL, বা সিঙ্গেল-নোড Go সার্ভিসে) প্রোডাকশনেও SQLite দারুণ পারফর্ম করে—যদি সঠিকভাবে টিউন করা হয়!

---

## ১. SQLite প্রোডাকশন টিউনিং (`PRAGMA` সেটিংস)

ডিফল্ট কনফিগারেশনে SQLite একসাথে রিডার ও রাইটার ব্লক করে (`Journal Mode = DELETE`) এবং `SQLITE_BUSY` এরর দেয়। প্রোডাকশনে অবশ্যই এগুলো সেট করতে হবে:

```sql
PRAGMA journal_mode = WAL;        -- Write-Ahead Logging: রিডার ও রাইটার একসাথে চলবে!
PRAGMA synchronous = NORMAL;      -- WAL মোডে নিরাপদ ও অনেক দ্রুত
PRAGMA busy_timeout = 5000;       -- রাইট লক থাকলে ৫ সেকেন্ড অপেক্ষা করবে, সাথে সাথে ফেইল করবে না
PRAGMA foreign_keys = ON;         -- ডিফল্টভাবে SQLite FK এনফোর্স করে না!
PRAGMA cache_size = -64000;       -- ৬৪ MB পেজ ক্যাশ
```

---

## ২. Go-তে SQLite কনকারেন্সি প্যাটার্ন (`Single Writer Pool`)

যেহেতু SQLite ফাইলে এক মুহূর্তে একটি রাইটারই লিখতে পারে:
- **Writer Pool:** `dbWrite.SetMaxOpenConns(1)`! Go-এর ভেতরেই রাইটগুলো সিরিয়ালাইজড হবে—ফলে `SQLITE_BUSY` প্রায় শূন্যে নেমে আসে।
- **Reader Pool:** `dbRead.SetMaxOpenConns(runtime.NumCPU())` (`?mode=ro`)। WAL মোডে অসংখ্য রিডার কোনো ব্লক ছাড়াই প্যারালালি পড়তে পারবে!

### জনপ্রিয় Go ড্রাইভার:
1. `modernc.org/sqlite` — Pure Go (CGO লাগে না, ক্রস-কম্পাইলেশন সহজ)।
2. `github.com/mattn/go-sqlite3` — CGO-ভিত্তিক, অত্যন্ত ফাস্ট।

---

## ৩. অফলাইন Pure-Go প্যাকেজ রান

এই ফোল্ডারে `sqlite_store.go`-তে **Writer-1 / Multi-Reader WAL-স্টাইল কনকারেন্সি মডেল** ও প্র্যাগমাসমূহ Pure Go-তে ইমপ্লিমেন্ট ও টেস্ট করা হয়েছে:
```bash
go test -v -race ./15_DATABASE_ENGINEERING/04_SQLite/...
```
