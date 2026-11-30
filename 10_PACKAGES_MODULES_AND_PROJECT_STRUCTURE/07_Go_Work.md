# `go.work` — Multi-Module Workspaces (Monorepo ও লোকাল ডেভেলপমেন্ট)

যখন একটি মনোরিপোতে একাধিক সার্ভিস (`user-service`, `order-service`, `shared-lib`) থাকে, তখন প্রতিটি পরিবর্তন `shared-lib`-এ পুশ না করেই লোকালি টেস্ট করতে `go.work` ব্যবহার করা হয়।

```bash
go work init ./shared-lib ./order-service
```

তৈরি হওয়া `go.work` ফাইল:
```go
go 1.26

use (
    ./shared-lib
    ./order-service
)
```
**প্রোডাকশন টিপস:** অনেক টিম লোকাল `go.work` ব্যবহার করলেও CI/CD-তে `GOWORK=off` সেট করে প্রতিটি মডিউল আলাদাভাবে ভেরিফাই করে।
