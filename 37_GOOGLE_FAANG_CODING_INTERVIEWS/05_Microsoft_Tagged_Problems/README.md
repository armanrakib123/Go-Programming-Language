# 05. Microsoft-Tagged Coding Problems (বাংলা গাইড)

মাইক্রোসফটের কোডিং ইন্টারভিউতে **পয়েন্টার ম্যানিপুলেশন, ম্যাট্রিক্স ট্রাভার্সাল, ট্রি সিরিয়ালাইজেশন ও ক্লিন OOP/মডুলার কোড** খুব বেশি দেখা যায়। ইন্টারভিউয়াররা দেখেন আপনি **বাউন্ডারি কন্ডিশন** কতটা নিখুঁতভাবে হ্যান্ডেল করতে পারেন এবং আপনার কোড কতটা **প্রোডাকশন-রিডেবল**।

---

## এই ফোল্ডারের প্রবলেমসমূহ

| # | প্রবলেম | মূল কৌশল | সতর্কতা / এজ-কেস |
| :--- | :--- | :--- | :--- |
| ১ | **Spiral Matrix** | ৪টি বাউন্ডারি পয়েন্টার (`top, bottom, left, right`) | ১×N বা M×১ ম্যাট্রিক্সে ডুপ্লিকেট প্রিন্ট এড়ানো (`top <= bottom` চেক) |
| ২ | **Copy List with Random Pointer** | Interweaving Nodes (`O(1)` Extra Space!) | অরিজিনাল লিস্ট আনমডিফায়েড রাখা (৩-পাস) |
| ৩ | **Serialize and Deserialize Binary Tree** | Pre-order DFS + Sentinel (`#`) | স্ট্রিং স্প্লিট ও পয়েন্টার অ্যাডভান্সমেন্ট |
| ৪ | **Search in Rotated Sorted Array** | Modified Binary Search | কোন অর্ধেকটি sorted তা আগে নির্ণয় করা |

---

## রান ও টেস্ট কমান্ড

```bash
go test -v ./37_GOOGLE_FAANG_CODING_INTERVIEWS/05_Microsoft_Tagged_Problems/...
```
