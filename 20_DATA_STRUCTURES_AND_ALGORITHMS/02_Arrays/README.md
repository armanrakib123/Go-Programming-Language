# ০২. Arrays & Slices

> **কখন ব্যবহার করবেন (Pattern Recognition):**
> - **Contiguous Subarray Sum (Maximum/Minimum):** Kadane's Algorithm (`O(n)`).
> - **3-way Partitioning / 0,1,2 সর্টিং:** Dutch National Flag Algorithm (`O(n)` time, `O(1)` space).
> - **Majority Element (> n/2 বার):** Boyer-Moore Voting Algorithm (`O(n)` time, `O(1)` space).
> - **In-place Array Manipulation:** Reversal Trick (Rotate Array), Prefix/Suffix Product.

---

## Go Slice বনাম Array (FAANG Critical Concept)
- Go-তে `[5]int` হলো value type (কপি হয়), কিন্তু `[]int` হলো **Slice Header** (Pointer, Length, Capacity — ২৪ বাইট)।
- `append` করার সময় capacity পূর্ণ হলে নতুন backing array তৈরি হয়। তাই ফাংশনের ভেতরে `append` করলে বাইরের স্লাইস আপডেট নাও হতে পারে।

---

## Time & Space Complexity সারণী

| Algorithm | Time Complexity | Space Complexity | মূল আইডিয়া |
| :--- | :--- | :--- | :--- |
| Kadane's Algorithm | $O(N)$ | $O(1)$ | নেগেটিভ চলমান যোগফল রিসেট করা |
| Dutch National Flag | $O(N)$ | $O(1)$ | `low`, `mid`, `high` তিনটি পয়েন্টার |
| Rotate Array (Reversal) | $O(N)$ | $O(1)$ | ৩ বার reverse করে রোটেট |
| Product Except Self | $O(N)$ | $O(1)$ (আউটপুট বাদে) | Prefix ও Suffix গুণফল |
| Boyer-Moore Voting | $O(N)$ | $O(1)$ | ক্যানডিডেট ও কাউন্টার ব্যালেন্সিং |
| Next Permutation | $O(N)$ | $O(1)$ | ডান থেকে প্রথম ড্রপ খুঁজে swap + reverse |

---

## Edge Cases (যা ভুলে গেলে টেস্ট ফেইল করে)
1. খালি স্লাইস (`len == 0`) বা ১টি এলিমেন্ট (`len == 1`)।
2. সবগুলো সংখ্যা **নেগেটিভ** (বিশেষ করে Kadane's Algorithm-এ `maxSum` কখনো `0` দিয়ে শুরু করবেন না, `nums[0]` দিয়ে শুরু করুন!)।
3. Rotate Array-তে `k > n` হলে `k = k % n` করা।
4. সব এলিমেন্ট সমান বা সম্পূর্ণ ডিসেন্ডিং অর্ডারে থাকা (`NextPermutation` -> পুরোটা reverse হবে)।
