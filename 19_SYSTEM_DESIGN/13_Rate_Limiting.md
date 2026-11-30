# Rate Limiting Algorithms — সিস্টেম ডিজাইন তুলনা

1. **Token Bucket (API Gateway স্ট্যান্ডার্ড):** Burst ট্রাফিক অ্যালাউ করে, কিন্তু গড় রেট সীমিত রাখে।
2. **Leaky Bucket:** আউটপুট রেট একদম সমান রাখে (Network shaping)।
3. **Fixed Window Counter:** সহজ, কিন্তু window সীমানায় **২x স্পাইক** হতে পারে!
4. **Sliding Window Log / Counter:** সবচেয়ে নির্ভুল; Redis `ZREMRANGEBYSCORE` বা দুই উইন্ডোর weighted average দিয়ে করা হয়।
- **Redis Atomic Check:** Race condition এড়াতে অবশ্যই **Lua Script** ব্যবহার করতে হবে।
