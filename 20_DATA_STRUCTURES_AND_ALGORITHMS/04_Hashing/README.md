# ০৪. Hashing & Hash Maps

> **কখন ব্যবহার করবেন (Pattern Recognition):**
> - **$O(N^2) \to O(N)$ অপটিমাইজেশন:** Two Sum, Complement খোঁজা।
> - **Subarray Sum == K:** Prefix Sum + HashMap (`prefixCount[currSum - k]`)।
> - **Longest Consecutive Sequence:** HashSet-এ ঢুকিয়ে কেবল sequence-এর শুরু (`num - 1` না থাকলে) থেকে সামনে গুনুন।
> - **Frequency Counting & Bucket Sort:** Top K Frequent Elements (`O(N)` without sorting)।

---

## Hash Map কীভাবে কাজ করে? (System Design & FAANG Favorite)
একটি Hash Table হ্যাশ ফাংশনের মাধ্যমে Key-কে Bucket Index-এ রূপান্তর করে:
```
Key ("apple") --> hash("apple") % capacity --> Bucket[3]
```
- **Collision Resolution:**
  1. **Separate Chaining:** প্রতিটি বাকেটে Linked List বা Bucket Array (Go-র `hmap` ৮ স্লটের বাকেট ও overflow bucket ব্যবহার করে; Go 1.24+ এ Swiss Table ব্যবহার হয়)।
  2. **Open Addressing (Linear Probing):** কলিশন হলে পরের খালি স্লট খোঁজা (Cache locality চমৎকার!)।
- **Load Factor ($\alpha = N / \text{Capacity}$):** সাধারণত ০.৭৫ পার হলে Rehashing (`2x` resize) করা হয়।

---

## Time & Space Complexity সারণী

| Algorithm | Time Complexity | Space Complexity |
| :--- | :--- | :--- |
| Two Sum | $O(N)$ | $O(N)$ |
| Longest Consecutive Sequence | $O(N)$ | $O(N)$ |
| Subarray Sum Equals K | $O(N)$ | $O(N)$ |
| Top K Frequent (Bucket Sort) | $O(N)$ | $O(N)$ |
| Valid Sudoku (9x9) | $O(1)$ (৮১ সেল) | $O(1)$ |

---

## Edge Cases
1. `SubarraySumEqualsK`-এ প্রথমেই `prefixCount[0] = 1` রাখতে ভুলবেন না (শূন্য ইনডেক্স থেকে শুরু হওয়া সাবঅ্যারে ধরার জন্য)।
2. ডুপ্লিকেট সংখ্যা থাকা সত্ত্বেও `LongestConsecutiveSequence`-এ `Set` ব্যবহার করলে ডুপ্লিকেট এড়ানো যায়।
3. নেগেটিভ সংখ্যা থাকতে পারে — তাই `SubarraySumEqualsK`-এ Sliding Window কাজ করবে না, HashMap-ই একমাত্র পথ!
