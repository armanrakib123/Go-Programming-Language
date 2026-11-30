# Shared-Nothing Architecture

প্রতিটি নোড স্বয়ংসম্পূর্ণ—নিজস্ব CPU, RAM এবং Disk ব্যবহার করে; কোনো শেয়ার্ড স্টোরেজ বা শেয়ার্ড মেমরি নেই।
- **সুবিধা:** নোড সংখ্যা বাড়ালে লিনিয়ারভাবে স্কেল করা যায় (No central lock contention)।
- **উদাহরণ:** Apache Kafka, Cassandra, CockroachDB, Vitess।
