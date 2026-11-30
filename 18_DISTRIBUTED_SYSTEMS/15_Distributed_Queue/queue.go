package distqueue

import (
	"sync"
	"time"
)

type Message struct {
	ID         string
	Body       string
	visibleAt  time.Time
}

type Queue struct {
	mu   sync.Mutex
	msgs []*Message
}

func NewQueue() *Queue { return &Queue{} }

func (q *Queue) Enqueue(id, body string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.msgs = append(q.msgs, &Message{ID: id, Body: body})
}

func (q *Queue) Lease(visibility time.Duration) (*Message, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := time.Now()
	for _, m := range q.msgs {
		if now.After(m.visibleAt) {
			m.visibleAt = now.Add(visibility)
			return m, true
		}
	}
	return nil, false
}

func (q *Queue) Ack(id string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i, m := range q.msgs {
		if m.ID == id {
			q.msgs = append(q.msgs[:i], q.msgs[i+1:]...)
			return true
		}
	}
	return false
}
