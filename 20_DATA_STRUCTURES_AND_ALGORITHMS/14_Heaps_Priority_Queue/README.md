# Heaps & Priority Queue (Top-K Elements ও Merge K Sorted Streams)

**FAANG মূল সূত্র:**
- **"Top K Largest"** -> **Size-K Min-Heap** ব্যবহার করুন! ($O(n \log k)$ Time, $O(k)$ Space!)
- **"Kth Smallest"** -> **Size-K Max-Heap** ব্যবহার করুন।
- **Running Median** -> Max-Heap (ছোট অর্ধেক) + Min-Heap (বড় অর্ধেক)!
টেস্ট রান: `go test -v ./20_DATA_STRUCTURES_AND_ALGORITHMS/14_Heaps_Priority_Queue`
