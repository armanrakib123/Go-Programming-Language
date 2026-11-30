# Redis with Go (`github.com/redis/go-redis/v9`)

Redis হলো ইন-মেমরি ডেটা স্ট্রাকচার সার্ভার—Cache-Aside, Distributed Lock, Rate Limiting (Sliding Window / Token Bucket), এবং Pub/Sub-এ ব্যবহৃত হয়।
**Cache Stampede (Thundering Herd) সমাধান:**
১. TTL-এ সামান্য random jitter যোগ করুন, যাতে সব key একসাথে expire না হয়।
২. `singleflight.Group` ব্যবহার করে একই সাথে ১০০ রিকোয়েস্ট এলে DB-তে মাত্র ১ বার কোয়েরি পাঠান!
টেস্ট রান: `go test -v ./15_DATABASE_ENGINEERING/19_Redis`
