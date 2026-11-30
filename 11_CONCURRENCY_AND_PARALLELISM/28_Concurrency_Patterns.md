# Go Concurrency Patterns — FAANG প্রোডাকশন আর্কিটেকচার গাইড

> *"Do not communicate by sharing memory; instead, share memory by communicating."* — Rob Pike

---

## ১. কখন Channel ব্যবহার করবেন বনাম কখন `sync.Mutex`?

| ক্ষেত্র | `channel` ব্যবহার করুন | `sync.Mutex` / `sync.RWMutex` ব্যবহার করুন |
| :--- | :--- | :--- |
| ডেটার মালিকানা (Ownership) হস্তান্তর | হ্যাঁ | না |
| Pipeline / Fan-Out / Fan-In / Worker Pool | হ্যাঁ | না |
| ইন-মেমরি Cache বা Shared Counter/Map প্রটেক্ট করা | না | হ্যাঁ (অনেক দ্রুত ও সরল) |
| অর্কেস্ট্রেশন, টাইমআউট, ক্যানসেলেশন (`select`) | হ্যাঁ | না |

---

## ২. শীর্ষ ৬টি প্রোডাকশন কনকারেন্সি প্যাটার্ন

1. **Worker Pool (Bounded Concurrency):**
   একসাথে ১০,০০০ goroutine না খুলে `N` সংখ্যক worker নির্দিষ্ট করা, যাতে DB বা CPU ওভারলোড না হয়।
2. **Fan-Out / Fan-In:**
   ভারী কাজ একাধিক worker-এ ভাগ করে রেজাল্ট একটি চ্যানেলে একত্র করা।
3. **Pipeline + `context.Context`:**
   প্রতিটি ধাপে `select` দিয়ে `<-ctx.Done()` চেক করা, যাতে মাঝপথে ক্যানসেল হলে পুরো পাইপলাইন থামে।
4. **Or-Done / Heartbeat Pattern:**
   দীর্ঘসময় চলা worker সুস্থ আছে কিনা মনিটর করা।
5. **Semaphore Pattern (`chan struct{}`):**
   `sem := make(chan struct{}, maxConcurrent)` দিয়ে কনকারেন্সি লিমিট করা।
6. **ErrGroup (Structured Concurrency):**
   কোনো একটি চাইল্ড টাস্ক error রিটার্ন করলে বাকি সব টাস্কের `context` অটোমেটিক ক্যানসেল করে দেওয়া।

---

## ৩. Rust-এর সাথে তুলনা (Go vs Rust Concurrency)

- **Go:** Goroutines (M:N scheduler) + Channels + Runtime Race Detector (`go test -race`)। ডেভেলপারকে সাবধান থাকতে হয় যাতে shared mutable state রেস না ঘটায়।
- **Rust:** Compile-time **Send / Sync** traits + Ownership/Borrow Checker (`Arc<Mutex<T>>`) — ডেটা রেস **কম্পাইল টাইমেই** অসম্ভব করে দেয়! Go-তে `Mutex` ও Ownership discipline মেনে চললে আপনি Rust-এর concurrency মডেলও সহজেই বুঝে যাবেন।

---

## ৪. Google / FAANG ইন্টারভিউ চেকলিস্ট
- সবসময় টেস্ট চালান: `go test -race ./...`
- যে `goroutine` চ্যানেলে লিখবে (sender), কেবল সেই চ্যানেল `close()` করবে।
- `sync.WaitGroup`-এর `Add(1)` অবশ্যই `go func()` চালু করার **আগে** কল করুন।
- `sync.Mutex` কখনো ভ্যালু হিসেবে কপি করবেন না (`go vet` এড়াতে পয়েন্টার রিসিভার ব্যবহার করুন)।
