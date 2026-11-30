# Integration Testing (`//go:build integration` & `testcontainers-go`)

ইউনিট টেস্ট থেকে ধীর DB/Docker ইন্টিগ্রেশন টেস্ট আলাদা রাখতে `//go:build integration` অথবা `if testing.Short() { t.Skip() }` ব্যবহার করুন!
টেস্ট রান: `go test -v ./21_TESTING_AND_QUALITY_ENGINEERING/04_Integration_Testing`
