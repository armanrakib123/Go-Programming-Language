# Build Tags (`//go:build`) — কন্ডিশনাল কম্পাইলেশন

Build Tags দিয়ে নির্ধারণ করা যায় কোন ফাইল কোন OS, Architecture, বা Test mode-এ কম্পাইল হবে।

## উদাহরণসমূহ
1. শুধুমাত্র Linux-এ কম্পাইল হবে:
   ```go
   //go:build linux
   ```
2. Integration টেস্ট আলাদা রাখতে:
   ```go
   //go:build integration
   ```
   রান করার কমান্ড: `go test -tags=integration ./...`
3. ফাইল নামের মাধ্যমে অটোমেটিক ট্যাগ: `file_windows.go`, `file_linux.go`, `file_amd64.go`।
4. এক ফোল্ডারে অনেক standalone `main()` উদাহরণ রাখতে: `//go:build ignore`।
