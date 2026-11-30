# 04. Meta (Facebook)-Tagged Coding Problems (বাংলা গাইড)

মেটা (Meta) কোডিং ইন্টারভিউ **গতি (Speed) ও নির্ভুলতা (Accuracy)**-এর ওপর সবচেয়ে বেশি জোর দেয়। ৪৫ মিনিটে সাধারণত **২টি মিডিয়াম বা ১টি মিডিয়াম + ১টি হার্ড** প্রবলেম একদম বাগ-ফ্রি লিখতে হয় এবং মুখে মুখে **Dry-Run (ট্রেস)** করে দেখাতে হয়।

---

## Meta ইন্টারভিউয়ের ৩টি গোল্ডেন নিয়ম

1. **প্রথম ৩ মিনিটে প্ল্যান লক করুন:** বেশি সময় নষ্ট না করে সরাসরি অপ্টিমাল অ্যাপ্রোচ বলে কোড শুরু করুন।
2. **কোড শেষে নিজেই ট্রেস করুন:** Meta ইন্টারভিউয়াররা সবসময় বলেন *"Walk me through your code with an example"*। ছোট ইনপুট + এজ কেস দিয়ে লাইন-বাই-লাইন ট্রেস করুন।
3. **স্পেস অপ্টিমাইজেশন:** Meta প্রায়ই ফলো-আপে জিজ্ঞেস করে *"Can you do this in O(1) extra space?"* (যেমন Two Pointers বা Stack/Count ব্যালেন্স)।

---

## এই ফোল্ডারের প্রবলেমসমূহ

| # | প্রবলেম | মূল কৌশল | টাইম ও স্পেস |
| :--- | :--- | :--- | :--- |
| ১ | **Valid Palindrome II** | Two Pointers + ১টি ক্যারেক্টার স্কিপ চেক | `O(N)` টাইম, `O(1)` স্পেস |
| ২ | **Lowest Common Ancestor (LCA)** | Post-order DFS | `O(N)` টাইম, `O(H)` স্পেস |
| ৩ | **Subarray Sum Equals K** | Prefix Sum + Hash Map (`prefix[sum-k]`) | `O(N)` টাইম, `O(N)` স্পেস |
| ৪ | **Binary Tree Vertical Order Traversal** | BFS + Column Index Mapping | `O(N)` টাইম ও স্পেস |
| ৫ | **Minimum Remove to Make Valid Parentheses** | Stack / Two-pass Balance | `O(N)` টাইম ও স্পেস |

---

## রান ও টেস্ট কমান্ড

```bash
go test -v ./37_GOOGLE_FAANG_CODING_INTERVIEWS/04_Meta_Tagged_Problems/...
```
