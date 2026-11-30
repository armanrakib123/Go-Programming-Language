package redispattern

import (
	"sync"
	"time"
)

type entry struct {
	val       string
	expiresAt time.Time
}

// MiniRedis একটি থ্রেড-সেফ TTL ইন-মেমরি Key-Value ক্যাশ।
type MiniRedis struct {
	mu   sync.RWMutex
	data map[string]entry
}

func NewMiniRedis() *MiniRedis { return &MiniRedis{data: make(map[string]entry)} }

func (r *MiniRedis) Set(key, val string, ttl time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var exp time.Time
	if ttl > 0 {
		exp = time.Now().Add(ttl)
	}
	r.data[key] = entry{val: val, expiresAt: exp}
}

func (r *MiniRedis) Get(key string) (string, bool) {
	r.mu.RLock()
	e, ok := r.data[key]
	r.mu.RUnlock()
	if !ok {
		return "", false
	}
	if !e.expiresAt.IsZero() && time.Now().After(e.expiresAt) {
		r.mu.Lock()
		delete(r.data, key)
		r.mu.Unlock()
		return "", false
	}
	return e.val, true
}
