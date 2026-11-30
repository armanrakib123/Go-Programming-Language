# Benchmark Testing (`go test -bench=. -benchmem` & `b.ReportAllocs()`)

Go-এর বিল্ট-ইন বেঞ্চমার্কিং টুল দিয়ে আপনি প্রতি অপারেশনে কত ন্যানোসেকেন্ড (`ns/op`), কত বাইট (`B/op`), এবং কতটি হিপ অ্যালোকেশন (`allocs/op`) হলো তা মাপতে পারেন!
- সতর্কতা: ফলাফল যেন কম্পাইলার ডেড-কোড এলিমিনেশন না করে, সেজন্য প্যাকেজ-লেভেল sink বা Go 1.24+ এর `b.Loop()` ব্যবহার করুন!
বেঞ্চমার্ক রান: `go test -bench=. -benchmem ./21_TESTING_AND_QUALITY_ENGINEERING/08_Benchmark_Testing`
