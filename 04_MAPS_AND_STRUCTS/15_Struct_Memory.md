# Struct Memory Alignment ও Padding — সিস্টেম পারফরম্যান্স অপ্টিমাইজেশন

FAANG-এ লো-ল্যাটেন্সি সার্ভিস বা মেমরি-ইন্টেনসিভ সিস্টেম ডিজাইনের সময় Struct-এর ফিল্ডগুলোর ক্রম (field ordering) মেমরি ব্যবহারে **২৫% থেকে ৫০% পর্যন্ত** পার্থক্য গড়ে দেয়!

---

## ১. Memory Alignment কী এবং কেন?

আধুনিক 64-bit CPU প্রতি সাইকেলে মেমরি থেকে **8 bytes (1 word)** একসাথে পড়ে। তাই `int64` বা pointer-এর ঠিকানা যদি 8-এর গুণিতকে না থাকে, CPU-কে দুইবার মেমরি রিড করতে হতো। এজন্য কম্পাইলার ফিল্ডগুলোর মাঝে ফাঁকা জায়গা (**Padding**) বসায়।

### বাজে অর্ডারিং (24 bytes):
```go
type BadStruct struct {
    A bool   // 1 byte + 7 bytes padding!
    B int64  // 8 bytes
    C bool   // 1 byte + 7 bytes padding!
}
// মোট সাইজ = 24 bytes!
```

### অপ্টিমাইজড অর্ডারিং (16 bytes — বড় থেকে ছোট ক্রম):
```go
type GoodStruct struct {
    B int64  // 8 bytes
    A bool   // 1 byte
    C bool   // 1 byte + 6 bytes padding
}
// মোট সাইজ = 16 bytes! (৩৩% মেমরি সাশ্রয়!)
```

---

## ২. Zero-Sized Struct `struct{}`
- `unsafe.Sizeof(struct{}{})` হলো **0 bytes**।
- তাই `map[string]struct{}` (Set) অথবা `chan struct{}` (Signaling channel)-এ কোনো ডেটা কপি বা অতিরিক্ত মেমরি খরচ হয় না।
- **গুরুত্বপূর্ণ সতর্কতা:** কোনো স্ট্রাক্টের **শেষ** ফিল্ড হিসেবে `struct{}` রাখলে কম্পাইলার তার পরে ১ বাইট padding যোগ করতে পারে (যাতে পরের মেমরির pointer অবৈধ না হয়); তাই `struct{}` প্রয়োজন হলে শুরুতে রাখুন।

---

## ৩. Rust-এর সাথে তুলনা
- Go ও Rust দুটোতেই কম্পাইলার ডিফল্টভাবে ফিল্ড align করে, তবে Rust-এর `#[repr(Rust)]` কম্পাইলারকে স্বয়ংক্রিয়ভাবে ফিল্ড reorder করে padding কমানোর অনুমতি দেয়; কিন্তু **Go কখনো ফিল্ড reorder করে না**—তাই Go-তে ফিল্ডগুলো বড় (`int64`, `string`, `slice`) থেকে ছোট (`int32`, `bool`, `byte`) ক্রমে সাজানো ডেভেলপারের দায়িত্ব!
- টুল: `fieldalignment` (golang.org/x/tools) দিয়ে অটোমেটিক চেক করা যায়।
