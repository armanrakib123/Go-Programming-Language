# SOLID Principles in Low-Level Design

LLD ইন্টারভিউতে এক্সটেনসিবিলিটি প্রমাণ করতে:
- **Strategy Pattern (OCP):** Parking Fee বা Elevator Scheduling-কে ইন্টারফেস রাখুন, যাতে নতুন রুল যোগ করলে মূল সিস্টেম না বদলায়।
- **Dependency Inversion (DIP):** High-level Controller কেবল Storage/Notifier ইন্টারফেসের ওপর নির্ভর করবে।
