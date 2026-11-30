# ০১. Complexity Analysis (Time & Space Complexity)

> **Google / FAANG ইন্টারভিউ টিপস:** ইন্টারভিউতে কোড লেখা শুরু করার আগেই আপনার অ্যালগরিদমের **Time Complexity** এবং **Space Complexity** (auxiliary space + recursion stack) স্পষ্টভাবে বলে দেওয়া বাধ্যতামূলক। Big-O আপনার সিস্টেম স্কেলেবিলিটি বোঝার মূল মাপকাঠি।

---

## কখন কোন Complexity আশা করবেন? (CP & Interview Constraints Guide)

আধুনিক বিচারক বা ইন্টারভিউয়ারের মেশিনে সাধারণত $10^7$ থেকে $10^8$ অপারেশন প্রতি সেকেন্ডে চলে। ইনপুট সাইজ $N$ দেখে অ্যালগরিদম অনুমান করা যায়:

| Input Size ($N$) | অনুমোদিত Time Complexity | সাধারণ Pattern / Algorithm |
| :--- | :--- | :--- |
| $N \le 10$ | $O(N!)$ | Permutation, Traveling Salesman |
| $N \le 20$ | $O(2^N)$ | Subsets, Bitmask DP, Backtracking |
| $N \le 500$ | $O(N^3)$ | Floyd-Warshall, Matrix Chain Multiplication |
| $N \le 5000$ | $O(N^2)$ | 2D DP, Nested Loops, Insertion Sort |
| $N \le 10^5$ | $O(N \log N)$ | Merge Sort, Binary Search, Heap, Segment Tree |
| $N \le 10^6$ | $O(N)$ | Two Pointers, Sliding Window, Hashing, Kadane |
| $N \le 10^{18}$ | $O(\log N)$ বা $O(1)$ | Binary Search, Fast Power, Math Formula |

---

## প্রধান Complexity ক্লাসগুলোর তুলনা

```
O(1) < O(log N) < O(sqrt(N)) < O(N) < O(N log N) < O(N^2) < O(2^N) < O(N!)
```

### ১. Amortized Complexity কী?
Go-তে `slice`-এ `append` করলে প্রতিবার মেমোরি বাড়ে না; ক্যাপাসিটি পূর্ণ হলে সাধারণত দ্বিগুণ (`2x` বা `1.25x` বড় সাইজে) হয়ে যায়। তাই $N$ টি `append` করতে মোট কপি হয় $\approx 2N$ বার — অর্থাৎ গড়ে প্রতিটি অপারেশন **$O(1)$ amortized**!

### ২. Space Complexity (Auxiliary vs Total)
- **Auxiliary Space:** ইনপুট ছাড়া অতিরিক্ত যত মেমোরি লাগে (যেমন `map`, নতুন `slice`, বা রিকার্শন কল স্ট্যাক)।
- **Recursion Stack:** একটি $N$ গভীরতার রিকার্শন $O(N)$ Auxiliary Space নেয়। Merge Sort-এ $O(N)$ অস্থায়ী অ্যারে + $O(\log N)$ স্ট্যাক = $O(N)$ Space।

---

## Go-তে সাধারণ ভুল (Pitfalls)
1. **Loop-এর ভেতরে String Concatenation (`s += "a"`):** Go-তে `string` immutable, তাই লুপে `+` করলে $O(N^2)$ টাইম ও মেমোরি লাগে। সর্বদা `strings.Builder` ব্যবহার করুন ($O(N)$)।
2. **Slice Re-slicing বনাম Copy:** `sub := arr[1:5]` করলে ব্যাকিং অ্যারে শেয়ার হয় ($O(1)$ space), কিন্তু বড় অ্যারের ছোট অংশ ধরে রাখলে পুরো অ্যারে GC হতে পারে না (memory leak)।
3. **Map Lookup:** Go `map`-এ লুকআপ গড়ে $O(1)$, তবে খারাপ হ্যাশ কলিশনে $O(N)$ হতে পারে (CP-তে anti-hash test থাকলে সাবধান)।

---

## CP / Interview টেমপ্লেট চেকলিস্ট

1. Brute force দিয়ে শুরু করুন এবং তার Big-O বলুন।
2. Bottleneck কোথায় (nested loop? repeated work?) তা চিহ্নিত করুন।
3. Space-Time Tradeoff ব্যবহার করুন (যেমন `map` দিয়ে $O(N^2) \to O(N)$)।
4. রিকার্শন কল স্ট্যাক এবং আউটপুট স্পেস আলাদা করে উল্লেখ করুন।
