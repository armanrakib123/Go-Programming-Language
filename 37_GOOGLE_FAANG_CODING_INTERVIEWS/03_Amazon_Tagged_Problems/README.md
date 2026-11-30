# 03. Amazon-Tagged Coding Problems & Leadership Principles (বাংলা গাইড)

অ্যামাজন ইন্টারভিউতে কোডিংয়ের পাশাপাশি **Leadership Principles (LP)** ৫০% গুরুত্ব বহন করে। কোডিং রাউন্ডের শুরুতে বা শেষে ১০-১৫ মিনিট LP প্রশ্ন করা হয় (STAR ফরম্যাটে উত্তর দিতে হয়: Situation, Task, Action, Result)।

---

## ১. Amazon-এর গুরুত্বপূর্ণ Leadership Principles ও কোডিং টিপস

1. **Customer Obsession & Ownership:** কোডে ইনপুট ভ্যালিডেশন, পরিষ্কার এরর/এজ-কেস হ্যান্ডলিং দেখান।
2. **Bias for Action:** প্রথমেই সহজ কাজ করা সমাধান (Working Solution) দিয়ে দ্রুত অপ্টিমাইজ করুন — আটকে থাকবেন না।
3. **Invent and Simplify:** জটিল নেস্টেড লুপ না লিখে পরিষ্কার হেল্পার ফাংশন ও প্রচলিত ডেটা স্ট্রাকচার (BFS, Heap, Topo Sort) ব্যবহার করুন।

---

## ২. এই ফোল্ডারের প্রবলেমসমূহ

| # | প্রবলেম | প্যাটার্ন | টাইম ও স্পেস |
| :--- | :--- | :--- | :--- |
| ১ | **Rotting Oranges** | Multi-source BFS | `O(M*N)` টাইম, `O(M*N)` স্পেস |
| ২ | **Top K Frequent Elements** | Bucket Sort (Linear!) | `O(N)` টাইম, `O(N)` স্পেস |
| ৩ | **Number of Islands** | Grid DFS / BFS | `O(M*N)` টাইম, `O(M*N)` স্পেস |
| ৪ | **Reorder Data in Log Files** | Custom Comparator (`slices.SortFunc`) | `O(M * N log N)` |
| ৫ | **Merge K Sorted Lists** | Min-Heap (`container/heap`) | `O(N log K)` টাইম, `O(K)` স্পেস |
| ৬ | **Course Schedule** | Topological Sort (Kahn's BFS) | `O(V + E)` টাইম ও স্পেস |

---

## রান ও টেস্ট কমান্ড

```bash
go test -v ./37_GOOGLE_FAANG_CODING_INTERVIEWS/03_Amazon_Tagged_Problems/...
```
