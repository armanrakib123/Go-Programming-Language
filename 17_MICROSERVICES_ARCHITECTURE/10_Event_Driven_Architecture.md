# Event-Driven Architecture (EDA)

একটি সার্ভিসে কিছু ঘটলে সেটি Event পাবলিশ করে (যেমন `OrderCreated`), এবং আগ্রহী কনজিউমার সার্ভিসগুলো স্বাধীনভাবে রিঅ্যাক্ট করে।
- **Event Notification:** হালকা নোটিফিকেশন (`{order_id: 12}`)।
- **Event-Carried State Transfer:** কনজিউমার যেন কলার সার্ভিসকে কল না করেই কাজ করতে পারে, তাই পুরো payload ইভেন্টে পাঠানো।
- **Idempotent Consumers:** At-least-once delivery-তে একই ইভেন্ট ২ বার আসতে পারে, তাই `event_id` deduplicate করতে হবে।
