# Allocation Optimization (Escape Analysis ও `sync.Pool`)

- `go build -gcflags="-m" ./...` দিয়ে দেখুন কোন ভ্যারিয়েবল Heap-এ escape করছে!
- গরম লুপে `fmt.Sprintf` বা বারবার `make([]byte, 4096)` না করে `strconv.Append*` ও `sync.Pool` ব্যবহার করুন।
- ইন্টারফেসে ছোট স্ট্রাক্ট বক্স করলে অনেক সময় হিপ অ্যালোকেশন হয়—Generics দিয়ে তা এড়ানো যায়!
