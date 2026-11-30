# 01. LeetCode ও Blind 75 / NeetCode 150 রোডম্যাপ (বাংলা গাইড)

FAANG (Google, Meta, Amazon, Microsoft, Apple) কোডিং ইন্টারভিউ ক্র্যাক করার জন্য **অন্ধভাবে ৫০০+ প্রবলেম সলভ করা নয়**, বরং **কোর প্যাটার্ন (Core Patterns)** আয়ত্ত করা সবচেয়ে জরুরি। এই ফোল্ডারে Blind 75 ও NeetCode 150-এর বাংলা রোডম্যাপ এবং সবচেয়ে গুরুত্বপূর্ণ প্যাটার্নগুলোর Idiomatic Go ইমপ্লিমেন্টেশন দেওয়া আছে।

---

## ১. প্যাটার্ন শেখার অর্ডার (Mermaid Roadmap)

```mermaid
flowchart TD
    A["1. Arrays & Hashing"] --> B["2. Two Pointers"]
    A --> C["3. Sliding Window"]
    B --> D["4. Stack / Monotonic Stack"]
    C --> D
    D --> E["5. Binary Search"]
    E --> F["6. Linked List"]
    F --> G["7. Trees (DFS / BFS)"]
    G --> H["8. Tries"]
    G --> I["9. Heap / Priority Queue"]
    I --> J["10. Backtracking"]
    J --> K["11. Graphs (BFS, DFS, Union-Find, Topo Sort)"]
    K --> L["12. 1D & 2D Dynamic Programming"]
    L --> M["13. Greedy & Intervals"]
    M --> N["14. Bit Manipulation & Math"]
```

---

## ২. Blind 75 বনাম NeetCode 150 — কৌশলগত রোডম্যাপ

| ধাপ | ক্যাটাগরি | সময় বরাদ্দ | মাস্টার করার মূল কৌশল | ক্লাসিক উদাহরণ |
| :--- | :--- | :--- | :--- | :--- |
| **সপ্তাহ ১** | `Arrays & Hashing` | ৪ দিন | `map[int]int`, Frequency count, Prefix Sum | Two Sum, Group Anagrams, Top K Frequent |
| **সপ্তাহ ১** | `Two Pointers & Sliding Window` | ৪ দিন | Sorted array squeeze, Expand-Shrink invariant | Valid Palindrome, 3Sum, Longest Substring Without Repeating |
| **সপ্তাহ ২** | `Stack & Binary Search` | ৫ দিন | Monotonic stack, `left <= right` vs `left < right` | Valid Parentheses, Daily Temperatures, Search in Rotated Sorted Array |
| **সপ্তাহ ২** | `Linked List` | ৩ দিন | Dummy node, Fast & Slow pointer (`Floyd's Cycle`) | Reverse List, Merge Two Lists, LRU Cache |
| **সপ্তাহ ৩** | `Trees & Tries` | ৭ দিন | Pre/In/Post-order DFS, Level-order BFS, LCA | Invert Tree, Validate BST, Serialize/Deserialize Tree |
| **সপ্তাহ ৪** | `Heap & Backtracking` | ৬ দিন | Top-K (`container/heap`), Choose-Explore-Unchoose | Kth Largest, Merge K Lists, Subsets, Word Search |
| **সপ্তাহ ৫-৬** | `Graphs & Union-Find` | ১০ দিন | Visited set, Kahn's Algo (In-degree), DSU | Number of Islands, Clone Graph, Course Schedule |
| **সপ্তাহ ৭-৮** | `Dynamic Programming & Greedy` | ১২ দিন | State definition, Recurrence, Memoization -> Tabulation | Climbing Stairs, Coin Change, LIS, Edit Distance, Jump Game |

---

## ৩. FAANG ইন্টারভিউতে Go ব্যবহার করার গোল্ডেন টিপস

1. **String Immortality ও `[]byte` / `[]rune`:** Go-তে `string` immutable। লুপের ভেতর `s += ch` করলে `O(N^2)` টাইম লাগে। সবসময় `strings.Builder` বা `[]byte` ব্যবহার করুন। Unicode হলে `[]rune(s)` ব্যবহার করুন।
2. **Slice Pitfalls:** সাব-স্লাইস বা `append` করার সময় ব্যাকিং অ্যারে শেয়ার হয়। Backtracking-এ রেজাল্ট সেভ করার আগে অবশ্যই `copy(tmp, path)` করবেন!
3. **Map Iteration Order:** Go-তে `map` ইটারেশন **Randomized**। কখনো ম্যাপের অর্ডারের ওপর নির্ভর করবেন না।
4. **Heap Interface:** Go স্ট্যান্ডার্ড লাইব্রেরিতে `container/heap` ব্যবহারের আগে `Len`, `Less`, `Swap`, `Push`, `Pop` মুখস্থ রাখুন (অথবা দ্রুত লিখে ফেলার অভ্যাস করুন)।

---

## ৪. কীভাবে কোড টেস্ট করবেন

```bash
go test -v -race ./37_GOOGLE_FAANG_CODING_INTERVIEWS/01_LeetCode/...
```
