# `golangci-lint` — ইন্ডাস্ট্রি স্ট্যান্ডার্ড মেটা-লিন্টার

`.golangci.yml`-এ জনপ্রিয় লিন্টারসমূহ:
- `errcheck`: আনহ্যান্ডলড এরর ধরে।
- `govet` + `staticcheck`: গভীর স্ট্যাটিক অ্যানালাইসিস।
- `ineffassign`: অব্যবহৃত ভ্যারিয়েবল অ্যাসাইনমেন্ট।
- `gocritic` / `revive`: Go style ও idiomatic কোড পরামর্শ।
- `gosec`: হার্ডকোডেড সিক্রেট ও নিরাপত্তাজনিত দুর্বলতা ধরে।
রান কমান্ড: `golangci-lint run ./...`
