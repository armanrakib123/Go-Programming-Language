# `go vet` — স্ট্যাটিক কোড অ্যানালাইসিস

`go vet ./...` কম্পাইলার যা ধরে না এমন সূক্ষ্ম বাগ খুঁজে বের করে:
- `Printf` ফরম্যাট স্ট্রিং অমিল
- `sync.Mutex` ভ্যালু হিসেবে কপি করা (`copylocks`)
- Unreachable code বা ভুল struct tag
- Loop variable / lostcancel (`context.WithCancel` কল করে `cancel()` না করা)
