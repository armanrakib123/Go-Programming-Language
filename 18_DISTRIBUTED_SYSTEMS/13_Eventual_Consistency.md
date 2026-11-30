# Eventual Consistency ও Conflict Resolution (CRDTs, LWW, Read Repair)

- **Last-Write-Wins (LWW):** সহজ, কিন্তু clock skew হলে ডেটা হারানোর ঝুঁকি থাকে।
- **Read Repair & Anti-Entropy (Merkle Trees):** পড়ার সময় পুরোনো রেপ্লিকা ঠিক করা ও ব্যাকগ্রাউন্ডে হ্যাশ ট্রি মিলিয়ে সিঙ্ক করা (Cassandra/Dynamo)।
- **CRDTs (Conflict-free Replicated Data Types):** এমন গাণিতিক ডেটা স্ট্রাকচার (G-Counter, PN-Counter, OR-Set) যা নেটওয়ার্ক সিঙ্ক হলে কোনো কোঅর্ডিনেশন ছাড়াই অটোমেটিক মার্জ হয়!
