# Clock & Time — Physical Clocks, NTP, Lamport Clocks ও TrueTime

- **NTP Skew:** দুটি সার্ভারের ঘড়ি ১০-১০০ms আলাদা হতে পারে; কখনোই ডিস্ট্রিবিউটেড সিস্টেমে ইভেন্ট সাজানোর জন্য `time.Now()`-এর ওপর অন্ধভাবে ভরসা করবেন না!
- **Monotonic vs Wall Clock:** ডুরেশন মাপতে Monotonic (`time.Since`), টাইমস্ট্যাম্প দেখাতে Wall Clock।
- **Lamport & Vector Clocks:** Causal ordering ("A ঘটার পরে B ঘটেছে") ট্র্যাক করতে লজিক্যাল কাউন্টার।
- **Google TrueTime (Spanner):** GPS + Atomic Clocks দিয়ে অনিশ্চয়তার ব্যবধান মাত্র কয়েক মিলিসেকেন্ডে নামিয়ে External Consistency দেয়!
