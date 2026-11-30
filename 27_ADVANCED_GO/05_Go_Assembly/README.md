# Go Assembly (Plan 9 Syntax)

Go-এর স্ট্যান্ডার্ড লাইব্রেরির `crypto/sha256`, `math/bits`, ও `runtime` SIMD (`AVX2`/`NEON`) স্পিডের জন্য Plan 9 Assembly (`.s` ফাইল) ব্যবহার করে।
যেকোনো Go ফাইলের অ্যাসেম্বলি দেখতে চালান:
```bash
go tool compile -S main.go
```
টেস্ট/ইনস্পেকশন দিয়ে Bounds Check Elimination (BCE) নিশ্চিত করা যায়!
