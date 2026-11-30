# Benchmark Optimization (`benchstat` দিয়ে A/B তুলনা)

দুটি ইমপ্লিমেন্টেশনের তুলনা করতে:
```bash
go test -bench=. -count=6 ./22_DEBUGGING_AND_PROFILING/10_Benchmark_Optimization > old.txt
```
তারপর `benchstat old.txt new.txt` দিয়ে statistical significance ($p < 0.05$) যাচাই করুন!
টেস্ট রান: `go test -v ./22_DEBUGGING_AND_PROFILING/10_Benchmark_Optimization`
