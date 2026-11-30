# CPU Optimization — Algorithmic Win ও Compiler Hints

- ডেটা স্ট্রাকচার $O(n^2) \to O(n \log n)$ করাই সবচেয়ে বড় গেইন।
- Regex ও JSON ট্যাগ পার্সিং একবার ইনিশিয়ালাইজ করে রিইউজ করুন।
- Go 1.21+ **PGO (Profile-Guided Optimization)**: প্রোডাকশন `default.pgo` দিয়ে বিল্ড করলে কম্পাইলার হট ফাংশনগুলো ইনলাইন করে **2–14%** বিনামূল্যে স্পিড বাড়ায়!
