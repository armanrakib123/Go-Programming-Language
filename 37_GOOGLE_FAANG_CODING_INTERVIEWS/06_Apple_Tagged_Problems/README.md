# 06. Apple-Tagged Coding Problems (বাংলা গাইড)

অ্যাপল (Apple) ইন্টারভিউতে প্রতিটি টিম তাদের ডোমেইন অনুযায়ী প্রশ্ন করে (iOS/macOS, Cloud Services, Core ML), তবে কোডিং রাউন্ডে **মেমোরি এফিশিয়েন্সি (`O(1)` স্পেস), অ্যালগরিদমিক ক্র্যাফটসম্যানশিপ, স্ট্রিং প্রসেসিং ও স্লাইডিং উইন্ডো কাউন্টার** খুব জনপ্রিয়।

---

## এই ফোল্ডারের প্রবলেমসমূহ

| # | প্রবলেম | মূল কৌশল | অপ্টিমাইজেশন / ফলো-আপ |
| :--- | :--- | :--- | :--- |
| ১ | **Group Anagrams** | `[26]int` ক্যারেক্টার ফ্রিকোয়েন্সি কী | `O(N * K)` — স্ট্রিং সর্ট করার `O(K log K)` বাঁচে! |
| ২ | **Product of Array Except Self** | Prefix & Suffix Product | `O(1)` Extra Space (আউটপুট ছাড়া) |
| ৩ | **Word Break** | 1D DP + Word Set | Trie দিয়ে আরও অপ্টিমাইজ করা যায় |
| ৪ | **Design Hit Counter** | Circular Buffer `[300]` বা Queue | ফলো-আপ: অনেক হিট একসাথে এলে Fixed 300-Bucket Ring Buffer (`O(1)` স্পেস) + Mutex |

---

## রান ও টেস্ট কমান্ড

```bash
go test -v -race ./37_GOOGLE_FAANG_CODING_INTERVIEWS/06_Apple_Tagged_Problems/...
```
