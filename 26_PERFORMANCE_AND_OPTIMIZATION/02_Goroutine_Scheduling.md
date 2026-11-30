# Goroutine Scheduling — GMP Model (FAANG ইন্টারভিউ অত্যন্ত জনপ্রিয়!)

Go M:N শিডিউলার ব্যবহার করে (অনেক Goroutine অল্প কয়েকটি OS Thread-এ চলে):
- **G (Goroutine):** হালকা ইউজার-স্পেস থ্রেড (~2 KB stack, program counter)।
- **M (Machine):** আসল OS Thread।
- **P (Processor):** লজিক্যাল কনটেক্সট যার কাছে লোকাল **Run Queue (LRQ)** থাকে (`GOMAXPROCS` সংখ্যক P)।
- **Work Stealing:** একটি P-এর queue খালি হলে সে অন্য P-এর queue থেকে অর্ধেক G চুরি করে চালায়!
- **Preemption:** Go 1.14+ থেকে Asynchronous Signal-based Preemption আছে, যাতে tight `for {}` লুপও পুরো CPU আটকে না রাখে।
