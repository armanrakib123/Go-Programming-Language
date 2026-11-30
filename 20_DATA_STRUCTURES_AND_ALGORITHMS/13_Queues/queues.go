package queues

// CircularQueue ফিক্সড ক্যাপাসিটির O(1) রিং বাফার কিউ।
type CircularQueue struct {
	buf        []int
	head, size int
}

func NewCircularQueue(k int) *CircularQueue {
	return &CircularQueue{buf: make([]int, k)}
}

func (q *CircularQueue) Enqueue(v int) bool {
	if q.size == len(q.buf) {
		return false
	}
	tail := (q.head + q.size) % len(q.buf)
	q.buf[tail] = v
	q.size++
	return true
}

func (q *CircularQueue) Dequeue() (int, bool) {
	if q.size == 0 {
		return 0, false
	}
	v := q.buf[q.head]
	q.head = (q.head + 1) % len(q.buf)
	q.size--
	return v, true
}
