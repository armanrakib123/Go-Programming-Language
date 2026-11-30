# `internal/` প্যাকেজ — Go-এর কম্পাইলার-এনফোর্সড Encapsulation

Go-তে `internal/` নামের কোনো ডিরেক্টরির ভেতরে থাকা প্যাকেজ কেবল `internal/`-এর **প্যারেন্ট ডিরেক্টরি** (এবং তার সাবডিরেক্টরি)-এর ভেতর থেকেই ইম্পোর্ট করা যায়!

```text
my-service/
├── cmd/api/main.go        ✅ internal/auth ইম্পোর্ট করতে পারবে
├── internal/auth/jwt.go   🔒 বাইরের কোনো রিপো ইম্পোর্ট করতে পারবে না!
└── pkg/sdk/client.go      ✅ internal/auth ইম্পোর্ট করতে পারবে (একই root-এ থাকায়)
```

বাইরের কোনো প্রজেক্ট `github.com/org/my-service/internal/auth` ইম্পোর্ট করার চেষ্টা করলে **compile error: use of internal package not allowed** পাবে!
