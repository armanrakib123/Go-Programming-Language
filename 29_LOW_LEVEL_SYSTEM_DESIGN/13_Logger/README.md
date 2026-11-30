# LLD Problem 05: Async Thread-Safe Logger (Non-blocking Buffered Channel Sink)

লগার যেন মেইন HTTP রিকোয়েস্টকে ডিস্ক I/O-তে ব্লক না করে, সেজন্য বাফার্ড চ্যানেলে লগ পাঠিয়ে ব্যাকগ্রাউন্ড ওয়ার্কারে লেখা হয় ও `Close()`-এ সব ড্রেন করা হয়।
টেস্ট রান: `go test -v ./29_LOW_LEVEL_SYSTEM_DESIGN/13_Logger`
