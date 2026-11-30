# Race Detection (`go test -race ./...`)

Go-এর Race Detector রানটাইমে মেমরি অ্যাক্সেস ট্র্যাক করে Concurrent Data Race ধরে ফেলে।
CI/CD পাইপলাইনে সবসময় `go test -race ./...` চালানো বাধ্যতামূলক রাখুন!
(নোট: Windows-এ `-race` চালানোর জন্য MinGW/GCC অর্থাৎ `CGO_ENABLED=1` লাগে; Linux CI-তে এটি ডিফল্টভাবে কাজ করে।)
টেস্ট রান: `go test -v ./21_TESTING_AND_QUALITY_ENGINEERING/11_Race_Detection`
