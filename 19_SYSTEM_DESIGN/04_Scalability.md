# Scalability — Vertical vs Horizontal Scaling

- **Vertical Scaling (Scale Up):** এক মেশিনে বেশি CPU/RAM লাগানো। সহজ, কিন্তু হার্ডওয়্যার সীমা আছে ও Single Point of Failure!
- **Horizontal Scaling (Scale Out):** অসংখ্য সস্তা মেশিন যোগ করা। এর জন্য সার্ভিসগুলোকে **Stateless** রাখতে হয়, যাতে Load Balancer যেকোনো নোডে ট্রাফিক পাঠাতে পারে।
- **Read vs Write Scaling:** Read বাড়লে **Read Replicas + Redis Cache + CDN**; Write বাড়লে **Database Sharding + Kafka Write Buffering**!
