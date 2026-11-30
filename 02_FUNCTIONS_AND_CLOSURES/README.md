# মডিউল ০২: Functions এবং Closures — সম্পূর্ণ বাংলা গাইড

এই মডিউলে Go-এর ফাংশনাল সক্ষমতা, ক্লোজার, মেমরি স্কোপ এবং কল-স্ট্যাক আর্কিটেকচার বিস্তারিত আলোচনা করা হয়েছে।

---

## মূল শিক্ষণীয় বিষয়সমূহ

1. **Pass-by-Value:** Go-তে সব প্যারামিটার কপি হয়ে যায় (pointer-ও একটি value, যা মেমরি ঠিকানা কপি করে)।
2. **Multiple Return Values:** `(result, error)` প্যাটার্ন Go কোডকে predictable করে এবং silent exception এড়ায়।
3. **Closures:** এনক্লোজিং ফাংশনের ভ্যারিয়েবল ক্যাপচার করলে সেগুলো Heap-এ স্থানান্তরিত হতে পারে (`escape analysis`)।
4. **Higher-Order Functions:** ফাংশনকে ভ্যালু হিসেবে পাস ও রিটার্ন করা থেকেই Middleware ও Functional Options প্যাটার্ন জন্ম নেয়।
5. **Defer:** ফাংশন রিটার্নের ঠিক আগে **LIFO** ক্রমে চলে, তবে আর্গুমেন্টগুলো `defer` লাইনেই ইভ্যালুয়েট হয়।
6. **Call Stack:** প্রতিটি goroutine মাত্র ~2 KB স্ট্যাক নিয়ে শুরু হয় এবং প্রয়োজনে বড় হয়; তবে Go-তে automatic Tail Call Optimization নেই।

---

## ইন্টারভিউতে সবচেয়ে বেশি আসা প্রশ্ন

- `defer` + named return value কীভাবে আচরণ করে? (`05_Named_Return.go` দেখুন)
- Closure লুপ ভ্যারিয়েবল ক্যাপচারে Go 1.22-এর আগে ও পরের আচরণ কী? (`08_Closures.go` দেখুন)
- `defer` আর্গুমেন্ট কখন evaluate হয়? (`13_Defer_Execution.go` দেখুন)
