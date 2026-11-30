# Sharding / Partitioning — ডেটা একাধিক মেশিনে ভাগ করা

1. **Range-based Sharding:** `user_id 1..1M -> Shard 1`। সুবিধা: Range query দ্রুত; ঝুঁকি: **Hotspot** (সর্বশেষ ডেটায় সব ট্রাফিক)!
2. **Hash-based Sharding:** `hash(key) % N`। ডেটা সুষমভাবে ছড়ায়, কিন্তু `N` বদলালে সব ডেটা মুভ হয়!
3. **Consistent Hashing (Virtual Nodes সহ):** নোড যোগ/বিয়োগ হলে কেবল `1/N` অংশ ডেটা মুভ হয়!
4. **Celebrity Problem (Skewed Key):** কোনো শর্ডের ১টি key-তে মিলিয়ন হিট হলে key-এর সাথে random salt (`key_01..key_10`) যোগ করে ভাগ করা হয়।
