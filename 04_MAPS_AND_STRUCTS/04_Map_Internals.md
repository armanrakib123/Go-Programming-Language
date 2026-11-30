# Map Internals — Go Hash Map কীভাবে মেমরিতে কাজ করে? (FAANG Deep Dive)

Go-এর `map` শুধু একটি সাধারণ hash table নয়; Go 1.24+ থেকে Go-তে **Swiss Table** ভিত্তিক আধুনিক হ্যাশ ম্যাপ (এবং ঐতিহাসিকভাবে bucket-based `hmap`/`bmap`) ব্যবহৃত হয়। উভয় আর্কিটেকচারই cache locality এবং দ্রুত lookup-এর জন্য তৈরি।

---

## ১. ঐতিহাসিক `hmap` ও `bmap` (Buckets) ডিজাইন ও Swiss Table বিবর্তন

### ক্লাসিক `hmap` মডেল (ইন্টারভিউতে প্রায়ই জিজ্ঞাসা করা হয়):
- `hmap` struct-এ থাকে `count`, `B` ($2^B$ সংখ্যক bucket), `hash0` (hash seed), এবং `buckets` pointer।
- প্রতিটি bucket (`bmap`)-এ সর্বোচ্চ **৮টি key-value pair** থাকে:
  - প্রথমে ৮টি `tophash` (হ্যাশের উপরের ৮ বিট — দ্রুত mismatch ফিল্টার করতে)
  - তারপর ৮টি keys একসাথে, তারপর ৮টি values একসাথে (padding কমানোর জন্য!)
  - শেষে `overflow` bucket pointer।
- **Load Factor:** গড় ৬.৫ আইটেম প্রতি bucket পার হলে **Evacuation (Incremental Resizing)** শুরু হয় — পুরো টেবিল একসাথে ব্লক না করে ধীরে ধীরে কপি হয়!

### Go 1.24+ Swiss Tables:
- CPU SIMD / control bytes ব্যবহার করে খোলা অ্যাড্রেসিং (open addressing with groups of 8 slots) করে, যা লুপ প্রোবিং অনেক দ্রুত করে এবং মেমরি ওভারহেড কমায়।

---

## ২. ইন্টারভিউতে আসা গুরুত্বপূর্ণ প্রশ্নাবলী

1. **প্রশ্ন:** কেন Go ম্যাপের এলিমেন্টের Address (`&m["key"]`) নেওয়া যায় না?  
   **উত্তর:** ম্যাপ বড় (rehash/grow) হলে bucket মেমরির নতুন ঠিকানায় সরে যায়। তাই পুরোনো পয়েন্টার dangling হয়ে যেত! (`&m[k]` কম্পাইল এরর দেয়)।
2. **প্রশ্ন:** কোন কোন টাইপ Map-এর `Key` হতে পারে?  
   **উত্তর:** যেকোনো **Comparable** টাইপ (`int`, `string`, `bool`, pointer, array, এবং কেবল comparable ফিল্ডওয়ালা `struct`)। `slice`, `map`, বা `func` key হতে পারে না!
3. **প্রশ্ন:** ম্যাপ থেকে অনেক ডেটা `delete()` করলে কি মেমরি কমে?  
   **উত্তর:** না! ম্যাপের bucket মেমরি সাধারণত shrink হয় না; প্রচুর ডিলিটের পর মেমরি মুক্ত করতে নতুন ম্যাপে কপি করতে হয়।
