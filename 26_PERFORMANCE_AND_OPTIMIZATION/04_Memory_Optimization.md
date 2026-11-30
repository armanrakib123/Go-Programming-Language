# Memory Optimization — Cache Locality, Struct Padding & Arena/Pooling

1. Struct ফিল্ড বড় থেকে ছোট ক্রমে সাজিয়ে padding কমান।
2. Linked List-এর বদলে Contiguous Slice (`[]T`) ব্যবহার করলে CPU L1/L2 Cache Hit বাড়ে।
3. মেমরি-কনস্ট্রেইন্ড সার্ভারে `pprof` হিপ প্রোফাইল দিয়ে বড় ইন-মেমরি ম্যাপ বা স্লাইস রিটেনশন খুঁজে বের করুন।
