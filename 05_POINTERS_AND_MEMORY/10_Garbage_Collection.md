# গার্বেজ কালেকশন (Garbage Collection in Go - Overview)

Go একটি **Garbage Collected (GC)** ভাষা, তবে Java বা Python-এর পুরোনো GC-গুলোর মতো নয়। Go-এর GC শুরু থেকেই ডিজাইন করা হয়েছে **Ultra-Low Latency** (খুব কম "Stop-The-World" পজ) বজায় রাখার জন্য — সাধারণত **sub-millisecond (< 0.5ms)**!

---

## ১. Go কী ধরনের GC ব্যবহার করে?

Go ব্যবহার করে:
- **Concurrent** (অ্যাপ্লিকেশন গোরুটিন চলার সাথে সাথেই ব্যাকগ্রাউন্ডে চলে)
- **Tri-color Mark-and-Sweep** (সাদা, ধূসর, কালো রঙের গ্রাফ ট্রাভার্সাল)
- **Non-generational** (Java-এর মতো Young/Old generation নেই; Escape Analysis-ই short-lived অবজেক্ট স্ট্যাকে রেখে দেয়!)
- **Non-compacting** (অবজেক্টগুলোকে মেমোরিতে মুভ করে না; তার বদলে TCMalloc-স্টাইল size classes ব্যবহার করে fragmentation কমায়)

---

## ২. Tri-Color Mark-and-Sweep অ্যালগরিদম কীভাবে কাজ করে?

প্রতিটি Heap অবজেক্টকে তিনটি রঙের (রঙ মানে কেবল metadata bitmap-এ বিট ফ্ল্যাগ) একটিতে ধরা হয়:

```
  [White Set] (সাদা) ──> এখনো ভিজিট করা হয়নি। Sweep ফেজে এগুলো DELETE হবে!
       │
       ▼ (Root থেকে পাওয়া গেলে)
  [Grey Set]  (ধূসর) ──> ভিজিট করা হয়েছে, কিন্তু এর চাইল্ড পয়েন্টারগুলো স্ক্যান বাকি।
       │
       ▼ (সব চাইল্ড স্ক্যান হয়ে গেলে)
  [Black Set] (কালো) ──> জীবিত (Reachable) এবং এর সব চাইল্ডও স্ক্যান সম্পন্ন।
```

### ধাপসমূহ:
1. **Mark Setup (খুব সংক্ষিপ্ত STW):** Write Barrier চালু করা হয় এবং **GC Roots** (গ্লোবাল ভ্যারিয়েবল, সব গোরুটিনের স্ট্যাক, রেজিস্টার) থেকে পাওয়া অবজেক্টগুলোকে **Grey** করা হয়।
2. **Concurrent Marking:** ব্যাকগ্রাউন্ড GC ওয়ার্কাররা Grey অবজেক্ট পপ করে, তার ভেতরের সব পয়েন্টার ফলো করে White চাইল্ডদের **Grey** করে এবং নিজেকে **Black** করে। আপনার Go অ্যাপ্লিকেশন তখনও চলতে থাকে!
3. **Mark Termination (খুব সংক্ষিপ্ত STW):** Write Barrier বন্ধ করা হয় এবং শেষ মুহূর্তের কাজ শেষ করা হয়।
4. **Concurrent Sweeping:** যেসব অবজেক্ট এখনো **White** রয়ে গেছে, সেগুলো Unreachable (মৃত)। তাদের মেমোরি ফ্রি লিস্টে ফেরত দেওয়া হয়।

---

## ৩. কখন GC ট্রিগার হয়? (`GOGC` ও `GOMEMLIMIT`)

### ১. `GOGC` (Default = `100`)
যখন বর্তমান Live Heap মেমোরির পরিমাণ আগের GC সাইকেলের Live Heap-এর তুলনায় `GOGC%` বাড়ে, তখন নতুন GC সাইকেল শুরু হয়।
$$\text{Next GC Target} = \text{Live Heap} \times \left(1 + \frac{\text{GOGC}}{100}\right)$$
- উদাহরণ: আগের GC শেষে Live Heap ছিল **100 MB**, `GOGC=100` -> Heap **200 MB** হলে পরবর্তী GC চলবে।
- `GOGC=200` দিলে GC কম চলবে (CPU বাঁচবে, RAM বেশি লাগবে)।
- `GOGC=off` দিলে GC পুরোপুরি বন্ধ হয়ে যাবে (শুধু স্পেশাল টেস্ট বা শর্ট CLI-এর জন্য)।

### ২. `GOMEMLIMIT` (Go 1.19+ Game Changer!)
আগে কন্টেইনারে (Docker/K8s) মেমোরি লিমিট 1 GB থাকলে `GOGC=100` এর কারণে কখনো কখনো OOM (Out Of Memory) ক্র্যাশ হতো। এখন `GOMEMLIMIT=900MiB` সেট করলে Go runtime লিমিটের কাছাকাছি গেলে স্বয়ংক্রিয়ভাবে দ্রুত GC চালিয়ে OOM আটকায়!

---

## ৪. কোডে `runtime.GC()` ও `runtime/debug`

প্রোডাকশন কোডে ম্যানুয়ালি `runtime.GC()` কল করা **উচিত নয়** (এটি STW তৈরি করে)। তবে `debug.SetMemoryLimit(...)` বা `debug.SetGCPercent(...)` দিয়ে runtime টিউন করা যায়।

---

## ৫. FAANG ইন্টারভিউয়ে কমন প্রশ্ন

**প্রশ্ন:** *"Java বা .NET-এ Generational GC আছে, কিন্তু Go-তে কেন নেই?"*  
**উত্তর:** Generational GC-র মূল ধারণা হলো "বেশিরভাগ অবজেক্ট খুব অল্প সময়েই মারা যায়" (Infant Mortality)। কিন্তু Go-তে **Escape Analysis** কম্পাইল টাইমেই বেশিরভাগ short-lived অবজেক্টকে **Stack**-এ রেখে দেয়! ফলে হিপে মূলত অপেক্ষাকৃত দীর্ঘস্থায়ী অবজেক্টই আসে, এবং Non-generational concurrent tri-color GC-তে Write Barrier-এর ওভারহেডও কম থাকে।
