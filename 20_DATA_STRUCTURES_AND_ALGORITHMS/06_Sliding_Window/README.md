# ০৬. Sliding Window

> **কখন ব্যবহার করবেন (Pattern Recognition):**
> - প্রশ্নে **Contiguous Subarray** বা **Substring** নিয়ে সর্বোচ্চ/সর্বনিম্ন দৈর্ঘ্য, যোগফল বা কোনো শর্ত পূরণের কথা বলা থাকলে।
> - সাধারণত **অ-ঋণাত্মক (non-negative)** সংখ্যা বা ক্যারেক্টার ফ্রিকোয়েন্সি থাকে। (নেগেটিভ সংখ্যা থাকলে Prefix Sum + HashMap লাগে)।

---

## দুই ধরনের Sliding Window টেমপ্লেট

### ১. Fixed-Size Window (`k` দৈর্ঘ্যের উইন্ডো)
- প্রথম `k` এলিমেন্ট প্রসেস করুন।
- এরপর `right = k` থেকে শুরু করে নতুন এলিমেন্ট যোগ করুন এবং `left = right - k` এলিমেন্ট বাদ দিন।

### ২. Variable-Size Window (সবচেয়ে কমন FAANG প্যাটার্ন)
```go
left := 0
for right := 0; right < n; right++ {
    // ১. nums[right] উইন্ডোতে যোগ করুন (state আপডেট)
    for /* window invalid (অথবা min window হলে valid থাকা অবস্থায় shrink) */ {
        // ২. উত্তর আপডেট (যদি shortest খুঁজতে হয়)
        // ৩. nums[left] বাদ দিন এবং left++ করুন
    }
    // ৪. উত্তর আপডেট (যদি longest খুঁজতে হয়)
}
```

---

## Time & Space Complexity সারণী

| Problem | Time Complexity | Space Complexity |
| :--- | :--- | :--- |
| Max Sum Subarray of Size K | $O(N)$ | $O(1)$ |
| Longest Substring Without Repeating Chars | $O(N)$ | $O(\min(N, \Sigma))$ |
| Minimum Window Substring | $O(N + M)$ | $O(\Sigma)$ |
| Longest Repeating Character Replacement | $O(N)$ | $O(1)$ (`[26]int`) |
| Sliding Window Maximum (Monotonic Deque) | $O(N)$ | $O(K)$ |

---

## Edge Cases
1. `k > len(nums)` বা `k <= 0`।
2. `MinimumWindowSubstring`-এ `t` এর চেয়ে `s` ছোট হওয়া বা ম্যাচ না পাওয়া (`""` রিটার্ন)।
3. `LongestSubstringWithoutRepeating`-এ স্পেস/সিম্বল থাকতে পারে — তাই শুধু `'a'-'z'` না ধরে `byte` `[256]int` বা `map[rune]int` ব্যবহার করুন।
