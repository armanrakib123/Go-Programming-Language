# Fault Tolerance — Chaos, Redundancy ও Blast Radius সীমিতকরণ

- **Cell-Based Architecture (AWS/Google প্যাটার্ন):** পুরো ১০০% ইউজারকে এক ক্লাস্টারে না রেখে ১০টি স্বাধীন সেল (প্রতিটিতে ১০% ইউজার) রাখুন—একটি সেল ক্র্যাশ করলেও ৯০% ইউজার সুরক্ষিত থাকে!
- **Graceful Degradation:** ক্রিটিক্যাল পাথ চালু রেখে নন-ক্রিটিক্যাল ফিচার বন্ধ করা।
- **Circuit Breaker + Dead Letter Queue + Automated Canary Rollback**।
