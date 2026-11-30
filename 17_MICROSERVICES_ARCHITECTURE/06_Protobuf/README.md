# Protocol Buffers (Protobuf) — বাইনারি সিরিয়ালাইজেশন

Protobuf JSON-এর চেয়ে ৩–১০x ছোট এবং ৫–২০x দ্রুত, কারণ ফিল্ডের নামের বদলে **Field Tag Number** (`1`, `2`, `3`) ও Varint encoding ব্যবহার করে!
```protobuf
syntax = "proto3";
package order.v1;
message Order {
  string id = 1;
  int64 total_cents = 2;
}
```
**Backward Compatibility নিয়ম:** কখনোই বিদ্যমান tag number বদলাবেন না বা reuse করবেন না; মুছে দেওয়া ফিল্ডের নাম ও নম্বর `reserved` করুন!
টেস্ট রান: `go test -v ./17_MICROSERVICES_ARCHITECTURE/06_Protobuf`
