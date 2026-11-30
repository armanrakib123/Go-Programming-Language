# Stacks (LIFO — Valid Parentheses, MinStack, RPN Evaluator)

**Go-তে Stack:** সাধারণ `[]T` স্লাইস দিয়ে $O(1)$ amortized Push/Pop করা যায় (`st = append(st, x)`, `top = st[len(st)-1]`, `st = st[:len(st)-1]`)।
টেস্ট রান: `go test -v ./20_DATA_STRUCTURES_AND_ALGORITHMS/12_Stacks`
