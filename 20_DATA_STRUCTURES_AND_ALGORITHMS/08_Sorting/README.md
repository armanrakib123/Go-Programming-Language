# ০৮. Sorting Algorithms & Order Statistics

> **কখন ব্যবহার করবেন (Pattern Recognition):**
> - **Stable Sort প্রয়োজন হলে (যেমন অবজেক্টের একাধিক ফিল্ড সর্ট):** Merge Sort (`O(N log N)` worst-case)।
> - **In-place গড়পড়তা সবচেয়ে দ্রুত সর্টিং:** Randomized Quick Sort (`O(N log N)` avg)।
> - **K-th Largest / Smallest Element ($O(N)$ avg):** Quickselect।
> - **ছোট রেঞ্জের ইন্টিজার সর্টিং ($O(N + K)$):** Counting Sort বা Radix Sort।
> - **Inversion Count (কতগুলো পেয়ার উল্টো অর্ডারে আছে):** Merge Sort-এর `merge` ধাপে গণনা করা যায়।

---

## Go স্ট্যান্ডার্ড লাইব্রেরিতে Sorting
Go ১.২১+ এ **`slices.Sort` এবং `slices.SortFunc`** (Pattern-defeating Quicksort / pdqsort ব্যবহার করে) `sort.Slice`-এর চেয়ে দ্রুত ও জেনেরিক। যদি **Stable Sort** লাগে তবে `slices.SortStableFunc` ব্যবহার করুন।

---

## Time & Space Complexity সারণী

| Algorithm | Best | Average | Worst | Space | Stable? |
| :--- | :--- | :--- | :--- | :--- | :--- |
| Merge Sort | $O(N \log N)$ | $O(N \log N)$ | $O(N \log N)$ | $O(N)$ | হ্যাঁ |
| Quick Sort (Randomized) | $O(N \log N)$ | $O(N \log N)$ | $O(N^2)$ (অতি বিরল) | $O(\log N)$ | না |
| Heap Sort | $O(N \log N)$ | $O(N \log N)$ | $O(N \log N)$ | $O(1)$ | না |
| Counting Sort | $O(N + K)$ | $O(N + K)$ | $O(N + K)$ | $O(N + K)$ | হ্যাঁ |
| Quickselect | $O(N)$ | $O(N)$ | $O(N^2)$ | $O(1)$ | প্রযোজ্য নয় |

---

## Edge Cases
1. আগে থেকেই sorted বা reverse-sorted অ্যারে (Naive QuickSort-এ $O(N^2)$ হয় — তাই **Randomized Pivot** অপরিহার্য)।
2. সবগুলো এলিমেন্ট সমান হওয়া।
3. নেগেটিভ সংখ্যা (Counting Sort-এ `minVal` অফসেট নিয়ে হ্যান্ডেল করতে হয়)।
