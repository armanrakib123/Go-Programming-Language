# Message Queues in System Design (Kafka vs RabbitMQ vs SQS)

- **Asynchronous Processing:** ভারী কাজ (Video encoding, PDF generation, Email) HTTP রিকোয়েস্ট থেকে সরিয়ে Queue-তে দেওয়া (`202 Accepted`)।
- **Peak Shaving / Load Leveling:** ফ্ল্যাশ সেলের ১০০x স্পাইকে কিউ বাফার হিসেবে কাজ করে DB-কে বাঁচায়।
- **Ordering:** গ্লোবাল অর্ডারিং স্কেল করে না; পার-এনটিটি (`partition_key = user_id`) অর্ডারিং ব্যবহার করুন।
