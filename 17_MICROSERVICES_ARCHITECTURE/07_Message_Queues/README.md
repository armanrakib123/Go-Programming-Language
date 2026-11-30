# Message Queues — Async Decoupling ও Backpressure

Queue ব্যবহার করলে প্রোডিউসার ও কনজিউমারের গতি আলাদা থাকে, পিক ট্রাফিকে (Flash Sale) সার্ভার ক্র্যাশ না করে মেসেজ বাফারে জমা থাকে।
- **Delivery Guarantees:** At-most-once, **At-least-once** (সবচেয়ে প্রচলিত + Idempotency), Exactly-once (সবচেয়ে ব্যয়বহুল)।
- **Dead Letter Queue (DLQ):** নির্দিষ্ট সংখ্যক retry ব্যর্থ হলে খারাপ মেসেজ DLQ-তে সরানো হয় যেন মূল কিউ আটকে না যায়।
টেস্ট রান: `go test -v ./17_MICROSERVICES_ARCHITECTURE/07_Message_Queues`
