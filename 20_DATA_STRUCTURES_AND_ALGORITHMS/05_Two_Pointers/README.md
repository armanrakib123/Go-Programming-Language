# ০৫. Two Pointers

> **কখন ব্যবহার করবেন (Pattern Recognition):**
> - **Sorted Array বা String:** জোড়া/ত্রয়ী খোঁজা (`TwoSumII`, `ThreeSum`)।
> - **In-place Filtering/Deduplication:** Slow & Fast pointers (`RemoveDuplicates`)।
> - **Opposite Ends Convergence:** `left` ও `right` থেকে ভেতরে আসা (`ContainerWithMostWater`, `TrappingRainWater`)।

---

## মূল কনসেপ্ট (Opposite vs Same Direction)
1. **Opposite Direction (`l = 0, r = n-1`):** যখন অ্যারে sorted থাকে বা দুই প্রান্তের মিনিমাম/ম্যাক্সিমাম সিদ্ধান্ত নেয়।
2. **Same Direction (`slow = 0, fast = 0`):** `fast` স্ক্যান করে এবং `slow` বৈধ এলিমেন্টের অবস্থান ট্র্যাক করে।

---

## Time & Space Complexity সারণী

| Problem | Time Complexity | Space Complexity | মূল আইডিয়া |
| :--- | :--- | :--- | :--- |
| Two Sum II (Sorted) | $O(N)$ | $O(1)$ | যোগফল বড় হলে `r--`, ছোট হলে `l++` |
| 3Sum | $O(N^2)$ | $O(1)$ (output বাদে) | সর্ট করে ১টি ফিক্স + Two Sum II |
| Container With Most Water | $O(N)$ | $O(1)$ | ছোট উচ্চতার পয়েন্টারটি সরানো |
| Trapping Rain Water | $O(N)$ | $O(1)$ | `leftMax` ও `rightMax` তুলনা |
| Remove Duplicates | $O(N)$ | $O(1)$ | ইন-প্লেস `slow` পয়েন্টার |

---

## Edge Cases
1. **3Sum-এ Duplicate Skip:** `i`, `l`, এবং `r` তিন জায়গাতেই ডুপ্লিকেট বাদ দিতে হবে, নাহলে ডুপ্লিকেট ট্রিপলেট আসবে।
2. **Trapping Rain Water:** কমপক্ষে ৩টি বার না থাকলে পানি জমবে না (`len < 3` -> `0`)।
3. **Palindrome:** Alphanumeric ছাড়া বাকি অক্ষর বাদ দেওয়া এবং case-insensitive তুলনা।
