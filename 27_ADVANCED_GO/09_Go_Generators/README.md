# `go:generate` (`//go:generate` ডিরেক্টিভ)

সোর্স ফাইলের উপরে কমেন্ট লিখে `go generate ./...` চালালে যেকোনো কাস্টম টুল রান হয়:
```go
//go:generate stringer -type=OrderStatus
//go:generate mockgen -source=repo.go -destination=mock_repo.go
```
মনে রাখবেন `go build` স্বয়ংক্রিয়ভাবে `go:generate` চালায় না; জেনারেট করা `.go` ফাইল Git-এ কমিট করতে হয়!
