# ১০. Backtracking

> **কখন ব্যবহার করবেন (Pattern Recognition):**
> - যখন প্রশ্নে **সবগুলো বৈধ সমাধান (All possible combinations / permutations / subsets / board configurations)** বের করতে বলে।
> - ইনপুট সাইজ সাধারণত ছোট ($N \le 15..20$)।
> - **Constraint Satisfaction:** N-Queens, Sudoku Solver, Word Search।

---

## Backtracking-এর সার্বজনীন টেমপ্লেট (Choose -> Explore -> Unchoose)

```go
func backtrack(state, choices) {
    if isGoal(state) {
        saveCopy(state)
        return
    }
    for _, choice := range choices {
        if !isValid(choice) { // Pruning!
            continue
        }
        makeChoice(choice)    // Choose
        backtrack(nextState)  // Explore
        undoChoice(choice)    // Unchoose (Backtrack)
    }
}
```

---

## Time & Space Complexity সারণী

| Problem | Time Complexity | Space Complexity | Pruning টেকনিক |
| :--- | :--- | :--- | :--- |
| N-Queens | $O(N!)$ | $O(N)$ | `cols`, `diag1 (r-c)`, `diag2 (r+c)` বুলিয়ান সেট |
| Sudoku Solver | $O(9^{E})$ ($E$=খালি ঘর) | $O(1)$ (fixed 9x9) | Row, Col, 3x3 Box চেক |
| Permutations | $O(N \cdot N!)$ | $O(N)$ | `used[]` অ্যারে |
| Combination Sum | $O(2^{T/M})$ | $O(T/M)$ | আগে Sort করে `cand > remain` হলে `break` |
| Generate Parentheses | $O(\frac{4^n}{\sqrt{n}})$ (Catalan) | $O(N)$ | `close < open` শর্ত |
| Word Search (Grid) | $O(M \cdot N \cdot 3^L)$ | $O(L)$ | ইন-প্লেস `'#'` মার্কিং |

---

## Edge Cases
1. ডুপ্লিকেট এলিমেন্ট থাকলে আগে **Sort** করে `if i > start && nums[i] == nums[i-1] { continue }`।
2. Word Search-এ ব্যাকট্র্যাক করার সময় বোর্ডের অক্ষর পুনরুদ্ধার (`board[r][c] = saved`) করতে ভুলবেন না।
