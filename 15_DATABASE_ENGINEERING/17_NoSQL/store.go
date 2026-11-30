package nosql

import "sync"

// DocumentStore একটি সাধারণ ইন-মেমরি Document DB মডেল করে।
type Document map[string]any

type Collection struct {
	mu   sync.RWMutex
	docs map[string]Document
}

func NewCollection() *Collection { return &Collection{docs: make(map[string]Document)} }

func (c *Collection) Upsert(id string, doc Document) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.docs[id] = doc
}

func (c *Collection) FindByID(id string) (Document, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	d, ok := c.docs[id]
	return d, ok
}
