package mq

import "sync"

// PubSubBroker ইন-মেমরি টপিক-ভিত্তিক মেসেজ ব্রোকার।
type PubSubBroker struct {
	mu   sync.RWMutex
	subs map[string][]chan string
}

func NewPubSubBroker() *PubSubBroker {
	return &PubSubBroker{subs: make(map[string][]chan string)}
}

func (b *PubSubBroker) Subscribe(topic string, buf int) <-chan string {
	b.mu.Lock()
	defer b.mu.Unlock()
	ch := make(chan string, buf)
	b.subs[topic] = append(b.subs[topic], ch)
	return ch
}

func (b *PubSubBroker) Publish(topic, msg string) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, ch := range b.subs[topic] {
		select {
		case ch <- msg:
		default: // slow consumer drop protection
		}
	}
}
