# OOP vs Go — অবজেক্ট-ওরিয়েন্টেড প্রোগ্রামিংয়ের সাথে Go-এর তুলনা

Go কি একটি OOP (Object-Oriented) ভাষা? **হ্যাঁ এবং না!** Go-তে `class`, `extends`, `super`, বা method overloading নেই—কিন্তু Go OOP-এর আসল উদ্দেশ্যগুলো (Encapsulation, Polymorphism, Composition) আরও সহজ ও রক্ষণাবেক্ষণযোগ্যভাবে সমাধান করে।

---

## ১. তুলনামূলক ছক (Java/C++ OOP বনাম Go)

| ধারণা (Concept) | প্রচলিত OOP (Java/C++) | Go (Golang) |
| :--- | :--- | :--- |
| ডেটা ও বিহেভিয়ার | `class` | `struct` + `method` |
| ইনহেরিট্যান্স | `extends` (Class Hierarchy) | নেই! বদলে **Composition (Struct Embedding)** |
| পলিমরফিজম | Explicit `implements` / Virtual methods | **Implicit Interfaces** (Duck typing with compile-time safety) |
| Encapsulation | `public`, `private`, `protected` | প্যাকেজ-লেভেল: `Capital` (Exported) বনাম `lowercase` (Unexported) |
| Constructors | Special constructor method | Factory functions (`NewServer(...)`) |
| Generics / Templates | `<T>` | `[T Constraint]` (Go 1.18+) |

---

## ২. কেন Go Inheritance বাদ দিয়েছে? (FAANG সিস্টেম ডিজাইন দৃষ্টিকোণ)

1. **Fragile Base Class Problem:** Parent ক্লাসে সামান্য পরিবর্তনে অজান্তেই ২০টি child ক্লাস ভেঙে যায়।
2. **Tight Coupling:** Runtime polymorphism ব্যবহার করতে হলে parent-child সম্পর্ক আগে থেকেই জানতে হয়।
3. **Go-এর সমাধান — Structural Typing:** কোনো লাইব্রেরির `struct`-এর ওপরও আপনি নতুন interface define করে কাজ করতে পারেন, মূল লাইব্রেরির কোড না ছুঁয়েই!

---

## ৩. Rust-এর সাথে মানসিক সেতু (Go → Rust Bridge)

আপনি যদি ভবিষ্যতে **Rust** শিখতে চান, Go-এর এই মডিউলটি সরাসরি ভিত্তি তৈরি করে:
- Go-এর **`struct` + `method`** হলো Rust-এর **`struct` + `impl` block**।
- Go-এর **Implicit `interface`** হলো Rust-এর **`trait`** (তবে Rust-এ `impl Trait for Struct` explicitly লিখতে হয়, যা আরও explicit ও zero-cost static dispatch দেয়)।
- Go-এর **Composition over Inheritance** নীতি Rust-এও হুবহু একইভাবে প্রযোজ্য!

---

## ৪. Google / FAANG ইন্টারভিউ প্রশ্নোত্তর

- **প্রশ্ন:** Go-তে কি Method Overloading আছে?  
  **উত্তর:** না। একই নামে একাধিক মেথড বা ফাংশন রাখা যায় না; কারণ স্পষ্টতা (readability) ও টাইপ রেজোলিউশন সরল রাখা হয়েছে।
- **প্রশ্ন:** Interface কখন `nil` হয়?  
  **উত্তর:** কেবল তখনই যখন interface-এর ভেতরের dynamic type এবং dynamic value **দুটোই** `nil` থাকে। শুধু value `nil` হলে (typed nil) `iface == nil` হবে `false`!
