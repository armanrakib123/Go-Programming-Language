# CGO (`import "C"`) — C লাইব্রেরি কল ও এর মূল্য

**কেন CGO কেবল নিরুপায় হলে ব্যবহার করবেন ("CGO is not Go" — Dave Cheney):**
1. **Cross-compilation কঠিন হয়** (`CGO_ENABLED=0` স্ট্যাটিক বাইনারির সুবিধা হারায়)।
2. **C কল ওভারহেড:** Go goroutine-এর ২ KB স্ট্যাক থেকে বড় C OS থ্রেড স্ট্যাকে সুইচ করতে হয় (সাধারণ Go কলের চেয়ে ~৩০–১০০x ধীর!)।
3. **Memory Safety:** C কোডের মেমরি লিক Go GC পরিষ্কার করে না (`C.free` ম্যানুয়ালি করতে হয়)।
টেস্ট রান: `go test -v ./27_ADVANCED_GO/06_CGO`
