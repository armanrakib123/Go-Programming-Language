# 02. Google-Tagged Coding Problems (বাংলা Deep Dive)

গুগলের কোডিং ইন্টারভিউ (৪৫ মিনিট) অন্য কোম্পানি থেকে একটু আলাদা। এখানে শুধু কোড রান করানো নয়, **গুগল ইন্টারভিউয়াররা মূলত ৪টি বিষয় গভীরভাবে যাচাই করেন:**

1. **ক্লিন এজ-কেস হ্যান্ডলিং (Clean Edge-Case Handling):** Empty input, Negative values, Integer overflow, Disconnected graph, Duplicate nodes।
2. **কমপ্লেক্সিটি ডেরিভেশন (Complexity Derivation):** শুধু "O(N)" বললে হবে না — গ্রাফ প্রবলেমে `O(V + E)`, স্ট্রিং ম্যাচিংয়ে `O(N * L)`, আর স্পেসের ক্ষেত্রে Recursion Stack বনাম Heap Memory আলাদা করে ব্যাখ্যা করতে হবে।
3. **কোড স্ট্রাকচার ও মডুলারিটি:** হেল্পার ফাংশন, কনসিসটেন্ট নামকরণ, পরিষ্কার ইনভ্যারিয়েন্ট।
4. **ফলো-আপ স্কেলিং (Follow-up Scaling):** "যদি ডেটা মেমোরিতে না ধরে?", "যদি ১০ লাখ QPS আসে?", "যদি কনকারেন্ট রিড/রাইট হয়?" — যেমন `Logger Rate Limiter`-এ মেমোরি লিক ঠেকানো, বা `Median Finder`-এ স্ট্রিমিং বাকেট ব্যবহার।

---

## এই ফোল্ডারের প্রবলেমসমূহ

| # | প্রবলেম | কোর প্যাটার্ন | গুগলের ফলো-আপ প্রশ্ন |
| :--- | :--- | :--- | :--- |
| ১ | **Logger Rate Limiter** | Hash Map / Sliding Queue | মেমোরি বাউন্ডেড করতে Circular Buffer / Bucket + Mutex |
| ২ | **Snapshot Array** | Versioned Array + Binary Search | Sparse আপডেট হলে ফুল কপি এড়ানো (`O(log S)` get) |
| ৩ | **Evaluate Division** | Weighted Directed Graph + DFS/BFS | বারবার কোয়েরি এলে Union-Find with Weights |
| ৪ | **Merge Intervals & MyCalendar I** | Sorting / Interval Check | ডাইনামিক ইনসার্টের জন্য Balanced BST / Segment Tree |
| ৫ | **Shortest Path in Grid with Obstacles Elimination** | 3D State BFS `(r, c, remK)` | BFS প্রুনিং (`visited[r][c] >= remK` হলে স্কিপ) |
| ৬ | **Find Median from Data Stream** | Two Heaps (Max-Heap + Min-Heap) | সব সংখ্যা `[0, 100]` রেঞ্জে থাকলে Counting Array ব্যবহার |

---

## রান ও টেস্ট কমান্ড

```bash
go test -v -race ./37_GOOGLE_FAANG_CODING_INTERVIEWS/02_Google_Tagged_Problems/...
```
