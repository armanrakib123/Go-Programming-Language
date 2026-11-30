# Delve (`dlv`) — Go-এর অফিশিয়াল ডিবাগার

ইনস্টল: `go install github.com/go-delve/delv/cmd/dlv@latest`
প্রধান কমান্ড:
- `dlv debug ./cmd/api`: ডিবাগার সেশন শুরু করা
- `dlv test ./pkg/order`: টেস্টের ভেতরে ব্রেকপয়েন্ট দিয়ে ডিবাগ
- `b main.go:42` (Breakpoint), `n` (Next), `s` (Step In), `c` (Continue), `goroutines` (সব goroutine-এর স্টেট দেখা!), `p varName` (ভ্যারিয়েবল প্রিন্ট)।
