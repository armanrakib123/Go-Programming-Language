# GORM (`gorm.io/gorm`) — Go ORM ও প্রোডাকশন সতর্কতা

GORM দ্রুত CRUD ডেভেলপমেন্টের জন্য জনপ্রিয় (`db.WithContext(ctx).Where(...).Find(&users)`)।
**FAANG প্রোডাকশন টিপস:**
1. N+1 Query সমস্যা এড়াতে `Preload("Orders")` বা `Joins` সাবধানে ব্যবহার করুন।
2. বড় স্কেলে Reflection ওভারহেড কমাতে এবং SQL-এর ওপর পূর্ণ নিয়ন্ত্রণ রাখতে `sqlc` বা `pgx` বেশি পছন্দ করা হয়।
3. সবসময় `db.WithContext(ctx)` পাস করুন যেন HTTP timeout হলে DB query-ও cancel হয়!
টেস্ট রান: `go test -v ./15_DATABASE_ENGINEERING/14_GORM`
