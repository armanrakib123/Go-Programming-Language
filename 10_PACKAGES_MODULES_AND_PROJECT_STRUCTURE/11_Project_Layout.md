# Production Go Project Layout (FAANG-স্ট্যান্ডার্ড প্রজেক্ট কাঠামো)

ছোট সার্ভিসের জন্য কেবল `main.go` + কয়েকটি প্যাকেজই যথেষ্ট; মাঝারি ও বড় সার্ভিসের জন্য প্রচলিত স্ট্যান্ডার্ড:

```text
service-name/
├── cmd/
│   └── api/main.go          # Entrypoint (Wiring + Config + Graceful Shutdown)
├── internal/
│   ├── domain/              # Core Entities ও Interfaces (কোনো ফ্রেমওয়ার্ক ডিপেন্ডেন্সি নেই)
│   ├── service/             # Business Logic
│   ├── repository/          # PostgreSQL / Redis ইমপ্লিমেন্টেশন
│   └── transport/http/      # Handlers ও Middleware
├── pkg/                     # বাইরের প্রজেক্টের জন্য নিরাপদ শেয়ারযোগ্য লাইব্রেরি (ঐচ্ছিক)
├── migrations/              # SQL schema migrations
├── configs/                 # Config templates
├── go.mod
└── Makefile / Dockerfile
```

**সতর্কতা:** প্রজেক্ট শুরুতেই অতিরিক্ত ফোল্ডার বানিয়ে over-engineering করবেন না; প্রয়োজন অনুযায়ী ধাপে ধাপে ভাগ করুন।
