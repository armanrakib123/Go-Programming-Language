# Queues & Circular Deque (O(1) Ring Buffer ও Moving Average)

শিল্প-মানের কিউতে `q = q[1:]` না করে **Circular Ring Buffer** ব্যবহার করলে শূন্য অ্যালোকেশনে $O(1)$ Enqueue/Dequeue হয়!
টেস্ট রান: `go test -v ./20_DATA_STRUCTURES_AND_ALGORITHMS/13_Queues`
