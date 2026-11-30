# CAP Theorem & PACELC (FAANG ইন্টারভিউ অত্যাবশ্যকীয়)

## CAP Theorem:
নেটওয়ার্ক পার্টিশন (**P**) ঘটলে সিস্টেমকে বেছে নিতে হয়:
- **CP (Consistency + Partition Tolerance):** পার্টিশন হলে কিছু নোড Write রিজেক্ট করবে, কিন্তু কখনোই stale ডেটা দেবে না (যেমন Etcd, ZooKeeper, HBase)।
- **AP (Availability + Partition Tolerance):** পার্টিশন হলেও সব নোড উত্তর দেবে, পরে ডেটা সিঙ্ক হবে (যেমন DynamoDB, Cassandra)।

## PACELC (আরও বাস্তবসম্মত):
If **P**artition -> **A** or **C**; **E**lse (স্বাভাবিক অবস্থায়) -> **L**atency or **C**onsistency!
(কারণ রেপ্লিকেশনের জন্য অপেক্ষা করলে স্বাভাবিক অবস্থাতেও ল্যাটেন্সি বাড়ে!)
