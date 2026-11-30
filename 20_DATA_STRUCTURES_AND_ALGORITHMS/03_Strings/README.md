# ০৩. Strings & Pattern Matching

> **কখন ব্যবহার করবেন (Pattern Recognition):**
> - **Substring Search ($O(N + M)$):** KMP (LPS / Prefix Function) বা Rabin-Karp (Rolling Hash)।
> - **Palindrome:** Expand Around Center ($O(N^2)$ time, $O(1)$ space) অথবা Manacher's ($O(N)$)।
> - **Anagram / Frequency Matching:** Fixed 26-element array `[26]int` (ম্যাপের চেয়ে অনেক দ্রুত!) অথবা Unicode-এর জন্য `map[rune]int`।
> - **Prefix Grouping:** Sorting বা Character-by-character ভার্টিকাল স্ক্যানিং।

---

## Go-তে String হ্যান্ডলিংয়ের গুরুত্বপূর্ণ তথ্য
- Go-তে `string` হলো **UTF-8 encoded read-only byte slice**।
- `len(s)` **bytes** সংখ্যা দেয়, অক্ষর (**runes**) সংখ্যা নয়! বাংলা বা ইমোজি স্ট্রিংয়ে অক্ষর গুনতে `utf8.RuneCountInString(s)` বা `[]rune(s)` ব্যবহার করতে হয়।
- শুধুমাত্র ASCII (যেমন `'a'-'z'`) নিয়ে কাজ করলে `s[i]` (`byte`) সরাসরি ব্যবহার করা সবচেয়ে দ্রুত এবং মেমোরি-সাশ্রয়ী।

---

## Time & Space Complexity সারণী

| Algorithm | Time Complexity | Space Complexity | নোট |
| :--- | :--- | :--- | :--- |
| KMP Pattern Search | $O(N + M)$ | $O(M)$ | LPS (Longest Prefix Suffix) অ্যারে |
| Rabin-Karp (Rolling Hash) | $O(N + M)$ avg, $O(NM)$ worst | $O(1)$ | Multiple pattern search-এ চমৎকার |
| Longest Palindromic Substring | $O(N^2)$ | $O(1)$ | Odd ও Even দুই ধরনের সেন্টার চেক |
| Group Anagrams | $O(N \cdot K)$ | $O(N \cdot K)$ | `[26]int` key হিসেবে ব্যবহার করলে sorting লাগে না! |
| Longest Common Prefix | $O(S)$ (মোট ক্যারেক্টার) | $O(1)$ | প্রথম স্ট্রিং ধরে ভার্টিকাল তুলনা |

---

## Edge Cases
1. Empty string (`""`) বা pattern length > text length।
2. Unicode / Multi-byte characters বনাম ASCII।
3. Hash collision (Rabin-Karp-এ হ্যাশ মিললেও অক্ষর-বাই-অক্ষর যাচাই অবশ্যই করতে হবে)।
