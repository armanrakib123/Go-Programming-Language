# Interview Revision Cheat-Sheet (শেষ মুহূর্তের বাংলা রিভিশন)

## প্যাটার্ন চিহ্নিতকরণ (২ সেকেন্ডে সিদ্ধান্ত):
- Sorted Array / Monotonic Condition -> **Binary Search** ($O(\log n)$)
- Subarray / Substring Contiguous -> **Sliding Window** বা **Prefix Sum + HashMap**
- Top K / Kth / Merge K -> **Heap** ($O(n \log k)$)
- Dependency Order -> **Topological Sort (Kahn's)**
- Dynamic Connectivity / Grouping -> **Union-Find (DSU)**
- Next Greater/Smaller -> **Monotonic Stack**
- Shortest Path (Unweighted) -> **BFS**; (Weighted >=0) -> **Dijkstra**
- All Combinations / Permutations -> **Backtracking**
টেস্ট রান: `go test -v ./37_GOOGLE_FAANG_CODING_INTERVIEWS/10_Interview_Revision`
