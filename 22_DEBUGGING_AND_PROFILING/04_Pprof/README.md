# Pprof (`net/http/pprof` & `runtime/pprof`) — লাইভ প্রোডাকশন প্রোফাইলিং

**সতর্কতা:** কখনোই `net/http/pprof` পাবলিক পোর্টে (ইন্টারনেটে) উন্মুক্ত রাখবেন না! আলাদা ইন্টারনাল অ্যাডমিন পোর্ট (`127.0.0.1:6060`) ব্যবহার করুন।
কমান্ড:
```bash
go tool pprof -http=:8081 http://localhost:6060/debug/pprof/profile?seconds=15
go tool pprof -http=:8081 http://localhost:6060/debug/pprof/heap
```
টেস্ট রান: `go test -v ./22_DEBUGGING_AND_PROFILING/04_Pprof`
