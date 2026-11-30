# Domain-Driven Design (DDD) in Go

- **Entity:** ইউনিক ID আছে (`User`, `Order`)।
- **Value Object:** কোনো ID নেই, কেবল মান দিয়ে চেনা যায় ও immutable (`Money{Amount, Currency}`, `Email`)।
- **Aggregate & Aggregate Root:** একাধিক এনটিটি একসাথে একটি কনসিস্টেন্সি বাউন্ডারি (`Order` + `OrderItems`)—বাইরের কেউ কেবল `Order` রুটের মেথড দিয়েই ভেতরের আইটেম বদলাবে।
- **Bounded Context:** Billing context-এ "User" মানে পেমেন্ট মেথড; Shipping context-এ "User" মানে ঠিকানা!
