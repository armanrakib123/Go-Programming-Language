# মেমোরি প্রোফাইলিং ও অ্যানালাইসিস (`pprof`, Benchmarks & `go tool trace`)

প্রোডাকশনে মেমোরি লিক (Goroutine leak, Slice sub-slice memory leak, Unbounded map) ধরতে এবং কোডের অ্যালোকেশন অপ্টিমাইজ করতে **`pprof`** হলো Go ইঞ্জিনিয়ারদের সবচেয়ে শক্তিশালী অস্ত্র।

---

## ১. বেঞ্চমার্কে অ্যালোকেশন পরিমাপ (`-benchmem`)

টেস্ট ফাইলে (`*_test.go`) বেঞ্চমার্ক লিখে `-benchmem` চালালে প্রতিটি অপারেশনে কত বাইট ও কতবার অ্যালোকেশন হয়েছে তা দেখা যায়:

```go
func BenchmarkBuildString(b *testing.B) {
    for i := 0; i < b.N; i++ {
        // ... কোড ...
    }
}
```
```bash
go test -bench=. -benchmem ./...
```
আউটপুট:
```text
BenchmarkConcat-8       100000    12450 ns/op    53024 B/op    99 allocs/op
BenchmarkBuilder-8     2000000      580 ns/op     1024 B/op     3 allocs/op
```
লক্ষ্য করুন: `allocs/op` **99 থেকে 3**-এ নেমে এসেছে!

---

## ২. `pprof` দিয়ে হিপ প্রোফাইলিং (Live Production & CLI)

### উপায় ক: HTTP সার্ভারে `net/http/pprof` যুক্ত করা (সাবধানতা: শুধু ইন্টারনাল/প্রাইভেট পোর্টে!)
```go
import _ "net/http/pprof"

// পৃথক অ্যাডমিন পোর্টে চালু করুন (পাবলিক ইন্টারনেটে নয়)
go func() {
    log.Println(http.ListenAndServe("127.0.0.1:6060", nil))
}()
```

### উপায় খ: প্রোফাইল ক্যাপচার ও অ্যানালাইসিস
```bash
# ইন-ইউজ হিপ (Memory Leak খুঁজতে)
go tool pprof -http=:8081 http://127.0.0.1:6060/debug/pprof/heap

# টোটাল অ্যালোকেশন (GC Pressure / Alloc Churn খুঁজতে)
go tool pprof -alloc_space -http=:8081 http://127.0.0.1:6060/debug/pprof/heap

# কমান্ড লাইনে Top ফাংশন দেখা
go tool pprof -top -alloc_objects http://127.0.0.1:6060/debug/pprof/heap
```

### `inuse_space` বনাম `alloc_space` পার্থক্য (অত্যন্ত গুরুত্বপূর্ণ!):
| মোড | কী দেখায়? | কখন ব্যবহার করবেন? |
| :--- | :--- | :--- |
| **`inuse_space`** (ডিফল্ট) | বর্তমানে RAM-এ কত মেমোরি ধরে আছে (মুক্ত হয়নি) | **Memory Leak** / OOM ডিবাগ করতে |
| **`alloc_space`** | প্রোগ্রাম শুরু থেকে মোট কত মেমোরি অ্যালোকেট হয়েছে | **High GC CPU / Latency** কমাতে |

---

## ৩. প্রোডাকশনে ৩টি ক্লাসিক Go মেমোরি লিক এবং সমাধান

### লিক ১: বড় স্লাইস থেকে ছোট সাব-স্লাইস রাখা
```go
// BUG: 100MB ফাইল থেকে মাত্র 10 bytes রাখলেও পুরো 100MB backing array ফ্রি হয় না!
func getHeader(bigData []byte) []byte {
    return bigData[:10]
}

// FIX: নতুন স্লাইসে কপি করুন!
func getHeaderSafe(bigData []byte) []byte {
    header := make([]byte, 10)
    copy(header, bigData[:10])
    return header
}
```

### লিক ২: `map`-এ ডিলিট করলেও বাকেট মেমোরি না কমা
Go-তে `delete(m, key)` করলে এলিমেন্ট ডিলিট হয়, কিন্তু হ্যাশ ম্যাপের ভেতরের bucket array **কখনোই ছোট (shrink) হয় না**!
**সমাধান:** দীর্ঘস্থায়ী ক্যাশে মাঝে মাঝে নতুন ম্যাপে active এন্ট্রি কপি করে সোয়াপ করুন।

### লিক ৩: Goroutine Leak
একটি গোরুটিন চ্যানেল থেকে পড়ার জন্য চিরকাল ব্লক হয়ে থাকলে তার স্ট্যাক এবং তার রেফারেন্স করা সব হিপ অবজেক্ট কখনোই GC হয় না।
**সমাধান:** সবসময় `context.Context` (`ctx.Done()`) দিয়ে গোরুটিনের লাইফটাইম নিয়ন্ত্রণ করুন।

---

## ৪. বেঞ্চমার্ক প্রোফাইলিং (অফলাইন টেস্ট থেকে)
```bash
go test -bench=BenchmarkMyFunc -memprofile=mem.out
go tool pprof -http=:8080 mem.out
```
এর মাধ্যমে ফ্লেম গ্রাফ (Flame Graph) দেখে এক নজরে বোঝা যায় কোন লাইনটি সবচেয়ে বেশি মেমোরি অ্যালোকেট করছে!
