# Go Runtime Internals (`mcache`, `mcentral`, `mheap` মেমরি অ্যালোকেটর)

Go TCMalloc-অনুপ্রাণিত হায়ারার্কিকাল অ্যালোকেটর ব্যবহার করে:
- **Tiny Objects (< 16B, no pointers):** একসাথে প্যাক হয়।
- **Small Objects (<= 32KB):** প্রতিটি `P`-এর নিজস্ব **`mcache`**-এ থাকা ৬৭টি size class-এর যেকোনো একটি থেকে **lock-free** অ্যালোকেশন হয়! খালি হলে `mcentral` -> `mheap` থেকে নেয়।
- **Large Objects (> 32KB):** সরাসরি `mheap` থেকে অ্যালোকেট হয়।
