# Fiber Framework (`github.com/gofiber/fiber/v2`)

Fiber হলো Express.js-অনুপ্রাণিত ওয়েব ফ্রেমওয়ার্ক যা `net/http`-এর বদলে **`fasthttp`**-এর ওপর চলে।
- **শক্তি:** অত্যন্ত কম মেমরি অ্যালোকেশন ও অতি উচ্চ থ্রুপুট।
- **সতর্কতা:** `fasthttp`-এ `net/http` ইন্টারফেস বা HTTP/2 (সার্ভার পুশ/ডিফল্ট) সরাসরি মেলে না এবং `c.Params()`-এর মতো byte slice গুলো রিকোয়েস্ট শেষে reuse হয়—তাই goroutine-এ পাঠানোর আগে কপি (`utils.CopyString`) করতে হয়!
টেস্ট রান: `go test -v ./14_GO_BACKEND_FRAMEWORKS/04_Fiber`
