# SOLID Principles in Go

- **S — Single Responsibility:** `UserHandler` শুধু HTTP নেবে, `UserService` বিজনেস লজিক, `UserRepo` SQL।
- **O — Open/Closed:** নতুন Payment provider যোগ করতে মূল ফ্লো না বদলে নতুন struct দিয়ে `PaymentGateway` interface ইমপ্লিমেন্ট করুন।
- **L — Liskov Substitution:** ইন্টারফেস ইমপ্লিমেন্টকারী সব টাইপ চুক্তি (contract) ভঙ্গ না করে প্রতিস্থাপনযোগ্য হবে।
- **I — Interface Segregation:** ১–২ মেথডের ছোট ইন্টারফেস (`io.Reader`, `io.Writer`)।
- **D — Dependency Inversion:** হাই-লেভেল বিজনেস লজিক কংক্রিট Postgres-এর বদলে `Repository` interface-এর ওপর নির্ভর করবে।
