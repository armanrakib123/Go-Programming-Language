# Escape Analysis (এস্কেপ অ্যানালাইসিস)

**Escape Analysis** হলো Go কম্পাইলারের (compile-time) একটি অত্যন্ত বুদ্ধিমান স্ট্যাটিক অ্যানালাইসিস প্রক্রিয়া, যা নির্ধারণ করে কোন ভ্যারিয়েবল **Stack**-এ থাকবে এবং কোন ভ্যারিয়েবলকে বাধ্য হয়ে **Heap**-এ পাঠাতে ("escape" করতে) হবে।

---

## ১. কেন Escape Analysis জানা জরুরি?

Google বা Uber-এর মতো হাই-থ্রুপুট সার্ভিসে (যেখানে প্রতি সেকেন্ডে লক্ষাধিক রিকোয়েস্ট প্রসেস হয়), অপ্রয়োজনীয় Heap allocation মানেই:
1. মেমোরি খরচ বৃদ্ধি
2. Garbage Collector (GC)-কে বেশি কাজ করতে হওয়া -> **Tail Latency (p99)** বেড়ে যাওয়া!

---

## ২. কম্পাইলার কখন একটি ভ্যারিয়েবলকে Heap-এ পাঠায়?

নিচের ৫টি প্রধান কারণে একটি ভ্যারিয়েবল Heap-এ "escape" করে:

### কারণ ১: ফাংশন থেকে লোকাল ভ্যারিয়েবলের পয়েন্টার রিটার্ন করা
```go
func createUser() *User {
    u := User{Name: "Arafat"} // ফাংশন শেষ হলেও `u`-এর রেফারেন্স বাইরে যাচ্ছে!
    return &u                 // তাই `u` escapes to heap
}
```

### কারণ ২: ভ্যারিয়েবলের সাইজ কম্পাইল টাইমে জানা না থাকা বা অনেক বড় হওয়া
```go
n := 10000
s := make([]int, n)     // ডায়নামিক সাইজ -> escapes to heap
big := make([]byte, 1<<20) // 1 MB -> stack frame-এর চেয়ে বড় -> escapes to heap
```

### কারণ ৩: `interface{}` / `any` টাইপে অ্যাসাইন করা (Interface Boxing)
```go
x := 42
fmt.Println(x) // fmt.Println নেয় `...any` — ইন্ট্রিনসিক্স/রিফ্লেকশন থাকার কারণে `x` escapes to heap!
```

### কারণ ৪: Closure-এ ভ্যারিয়েবল ক্যাপচার ও রিটার্ন করা
```go
func counter() func() int {
    c := 0 // Closure রিটার্ন হচ্ছে, তাই `c` ফাংশন ফ্রেমের বাইরে বাঁচবে -> escapes to heap
    return func() int {
        c++
        return c
    }
}
```

### কারণ ৫: চ্যানেল বা শেয়ার্ড স্লাইস/ম্যাপে পয়েন্টার পাঠানো
```go
ch <- &localData // অন্য গোরুটিন কখন এটি পড়বে তা কম্পাইলার জানে না -> escapes to heap
```

---

## ৩. কীভাবে কম্পাইলারের Escape Analysis রিপোর্ট দেখবেন?

Go কম্পাইলারের `-gcflags="-m"` ফ্ল্যাগ ব্যবহার করে আপনি লাইন-বাই-লাইন দেখতে পারবেন কী হিপে যাচ্ছে!

```bash
go build -gcflags="-m" 05_POINTERS_AND_MEMORY/05_Pointer_Functions.go
# আরও বিস্তারিত কারণ দেখতে:
go build -gcflags="-m -m" 05_POINTERS_AND_MEMORY/05_Pointer_Functions.go
```

আউটপুটের নমুনা:
```text
./05_Pointer_Functions.go:42:2: moved to heap: count
./05_Pointer_Functions.go:49:13: ... argument does not escape
./05_Pointer_Functions.go:49:44: num escapes to heap
```

---

## ৪. Rust Borrow Checker বনাম Go Escape Analysis

```
Rust (Compile-Time Ownership):
  fn make_user() -> &User { let u = User{}; &u }
  ==> COMPILE ERROR! "cannot return reference to local variable `u`"
  (সমাধান: আপনি নিজেই `Box::new(u)` বা `User` value রিটার্ন করবেন।)

Go (Compile-Time Escape Analysis):
  func makeUser() *User { u := User{}; return &u }
  ==> COMPILES CLEANLY! "moved to heap: u"
  (কম্পাইলার স্বয়ংক্রিয়ভাবে `Box::new(u)`-এর কাজটি করে দেয়, এবং GC পরে ফ্রি করে।)
```

**সিস্টেমস ইনটুইশন:**
Rust আপনাকে *বাধ্য করে* আপনি যেন নিজেই মেমোরির মালিকানা (ownership) ও হিপ বক্সিং (`Box<T>`) সম্পর্কে সচেতন থাকেন। Go আপনাকে লেখার স্বাধীনতা দেয়, কিন্তু আপনার পারফরম্যান্স টিউন করতে হলে `-gcflags="-m"` দিয়ে দেখতে হবে Go কম্পাইলার কোথায় গোপনে `Box<T>` (heap allocation) বসিয়েছে!

---

## ৫. হট-পাথে Escape কমানোর প্রোডাকশন কৌশল

1. **ছোট Struct Value হিসেবে রিটার্ন করুন:** `*User`-এর বদলে `(User, error)` রিটার্ন করলে অনেক ক্ষেত্রে পুরো ডেটা স্ট্যাকেই থাকে।
2. **Buffer Reuse (`sync.Pool` বা Caller-supplied slice):** `func Read() []byte`-এর বদলে `func Read(buf []byte) int` (যেমন `io.Reader` করে!) ডিজাইন করুন — এতে zero-allocation কোড লেখা যায়।
3. **Logging হট-পাথে `fmt.Sprintf` বা `any` এড়িয়ে চলুন:** স্ট্রাকচার্ড লগার (যেমন `log/slog` বা `zap`) টাইপড ফিল্ড ব্যবহার করে allocation কমায়।
