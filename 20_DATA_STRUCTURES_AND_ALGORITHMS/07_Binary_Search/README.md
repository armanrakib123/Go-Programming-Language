# ০৭. Binary Search & Binary Search on Answer

> **কখন ব্যবহার করবেন (Pattern Recognition):**
> - সর্টেড অ্যারেতে সার্চ (`O(log N)`)।
> - Rotated Sorted Array-তে সার্চ বা মিনিমাম খোঁজা।
> - **Binary Search on Answer (অত্যন্ত গুরুত্বপূর্ণ Google/CP প্যাটার্ন):** যখন প্রশ্নে বলে *"Minimize the maximum..."* অথবা *"Maximize the minimum..."* এবং একটি Monotonic ফাংশন `canFinish(mid) -> bool` লেখা যায় (যেমন Koko Eating Bananas, Allocate Books, Capacity to Ship Packages)।

---

## Binary Search Bug-Free টেমপ্লেট

```go
// Lower Bound (প্রথম ইনডেক্স যেখানে nums[i] >= target)
l, r := 0, len(nums)
for l < r {
    mid := l + (r-l)/2
    if nums[mid] >= target {
        r = mid
    } else {
        l = mid + 1
    }
}
return l
```
এই half-open `[l, r)` প্যাটার্নে কখনো ইনফিনিট লুপ হয় না!

---

## Time & Space Complexity সারণী

| Algorithm | Time Complexity | Space Complexity |
| :--- | :--- | :--- |
| Standard Binary Search | $O(\log N)$ | $O(1)$ |
| LowerBound / UpperBound | $O(\log N)$ | $O(1)$ |
| Search in Rotated Sorted Array | $O(\log N)$ | $O(1)$ |
| Koko Eating Bananas (BS on Answer) | $O(N \log(\max(P)))$ | $O(1)$ |
| Median of Two Sorted Arrays | $O(\log(\min(M, N)))$ | $O(1)$ |

---

## Edge Cases
1. Integer overflow: `(l + r) / 2` না লিখে সর্বদা `l + (r-l)/2` লিখুন।
2. `len == 0` বা `len == 1`।
3. Rotated array আসলে ০ বার রোটেট হতে পারে (অর্থাৎ সম্পূর্ণ sorted)।
4. Median of Two Sorted Arrays-এ `nums1` বড় হলে swap করে ছোটটিতে বাইনারি সার্চ চালান যাতে $O(\log(\min(m,n)))$ নিশ্চিত হয় এবং ইনডেক্স আউট অব বাউন্ড না হয়।
