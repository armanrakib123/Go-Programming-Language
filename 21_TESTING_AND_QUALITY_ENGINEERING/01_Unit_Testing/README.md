# Unit Testing (`testing` প্যাকেজ ও `t.Helper`, `t.Cleanup`, `t.Parallel`)

- টেস্ট ফাইল সবসময় `_test.go` দিয়ে শেষ হবে।
- হেল্পার ফাংশনে `t.Helper()` দিন, যাতে ফেইল হলে আসল কল-লাইনে ত্রুটি দেখায়।
- `t.Cleanup(func(){...})` রিটার্ন ছাড়াই রিসোর্স পরিষ্কার করে।
টেস্ট রান: `go test -v ./21_TESTING_AND_QUALITY_ENGINEERING/01_Unit_Testing`
