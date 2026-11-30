# ০৯. Recursion & Divide and Conquer

> **কখন ব্যবহার করবেন (Pattern Recognition):**
> - কোনো বড় সমস্যাকে **একই ধরনের ছোট ছোট সাবপ্রবলেমে** ভাগ করা গেলে (Divide & Conquer)।
> - Tree, Graph DFS, Backtracking, এবং Dynamic Programming-এর ভিত্তি হলো Recursion।
> - **Binary Exponentiation ($a^b \pmod m$):** $O(\log b)$ সময়ে পাওয়ার নির্ণয়।

---

## Recursion ডিজাইনের ৩টি নিয়ম
1. **Base Case:** কোথায় রিকার্শন থামবে (এটা ভুললে Stack Overflow!)।
2. **Recurrence Relation:** ছোট সমস্যাগুলোর উত্তর থেকে বর্তমান উত্তর কীভাবে তৈরি হবে।
3. **Trust the Recursion (Leap of Faith):** ধরে নিন `f(n-1)` সঠিক উত্তর দেবে!

---

## Go-তে Recursion-এর গুরুত্বপূর্ণ সতর্কতা
- Go-তে **Tail-Call Optimization (TCO) নেই**। তবে goroutine stack ডায়নামিকভাবে বাড়ে (২ KB থেকে শুরু করে ১ GB পর্যন্ত), কিন্তু গভীর রিকার্শন ($> 10^5$ depth) হলে Iterative Stack ব্যবহার করাই ভালো।
- Slice পাস করার সময় Backtracking/Subset-এ **Copy (`append([]int(nil), path...)`)** না করলে পরে মিউটেট হয়ে সব রেজাল্ট নষ্ট হয়ে যায়!

---

## Time & Space Complexity সারণী

| Algorithm | Time Complexity | Space Complexity |
| :--- | :--- | :--- |
| FastPow (Binary Exponentiation) | $O(\log b)$ | $O(\log b)$ বা $O(1)$ |
| Tower of Hanoi | $O(2^N)$ | $O(N)$ |
| Subsets (Power Set) | $O(N \cdot 2^N)$ | $O(N)$ (recursion stack) |
| Josephus Problem | $O(N)$ | $O(1)$ (iterative) / $O(N)$ (recursive) |
| Reverse Stack Recursively | $O(N^2)$ | $O(N)$ |
