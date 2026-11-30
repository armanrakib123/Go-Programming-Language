# Database Migrations (`golang-migrate` / `goose` ও Zero-Downtime নিয়ম)

**Zero-Downtime Migration-এর ৩ ধাপ (Expand & Contract Pattern):**
1. **Expand:** নতুন কলাম NULL-able হিসেবে যোগ করুন; কোডে পুরোনো ও নতুন দুই কলামেই লিখুন।
2. **Backfill:** পুরোনো ডেটা ব্যাচ করে নতুন কলামে কপি করুন (পুরো টেবিল lock না করে!)।
3. **Contract:** কোড নতুন কলাম পড়তে শুরু করলে পুরোনো কলাম ড্রপ করুন।
টেস্ট রান: `go test -v ./15_DATABASE_ENGINEERING/16_Migrations`
