# `go get` ও `go install` — ডিপেন্ডেন্সি ও টুল ম্যানেজমেন্ট

- **`go get pkg@v1.2.3`**: প্রজেক্টের `go.mod`-এ নির্দিষ্ট ভার্সনের লাইব্রেরি যোগ বা আপডেট করে।
- **`go get -u ./...`**: ডিপেন্ডেন্সিগুলোকে সাম্প্রতিক minor/patch ভার্সনে আপগ্রেড করে।
- **`go get pkg@none`**: ডিপেন্ডেন্সি রিমুভ করে।
- **`go install cmd@latest`**: প্রজেক্টের `go.mod` না বদলে গ্লোবাল CLI বাইনারি (`golangci-lint`, `dlv`, `sqlc`) `$GOPATH/bin`-এ ইনস্টল করে।
- **Go 1.24+ Tool Directive:** `go get -tool <pkg>` দিয়ে প্রজেক্টের ভেতর dev-tool ভার্সন পিন করা যায় (`go tool <name>` দিয়ে রান হয়)।
