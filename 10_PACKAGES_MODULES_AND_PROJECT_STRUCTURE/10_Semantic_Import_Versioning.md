# Semantic Import Versioning (`v2+` মডিউল নিয়ম)

Go-এর বিখ্যাত **Import Compatibility Rule**: *"If an old package and a new package have the same import path, the new package must be backwards compatible with the old package."*

তাই মেজর ভার্সন `v2` বা তার বেশি হলে `go.mod`-এ অবশ্যই `/v2` সাফিক্স থাকতে হবে:
```go
module github.com/acme/payments/v2
```
এবং কোডে ইম্পোর্ট করতে হবে:
```go
import "github.com/acme/payments/v2"
```
**সুবিধা:** একই বাইনারির ভেতরে `v1` এবং `v2` পাশাপাশি কোনো conflict ছাড়াই চলতে পারে (Diamond Dependency Hell সমাধান!)।
