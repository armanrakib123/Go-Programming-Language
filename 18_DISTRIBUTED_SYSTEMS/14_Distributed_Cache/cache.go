package distcache

import (
	"hash/fnv"
	"sync"
)

type shard struct {
	mu   sync.RWMutex
	data map[string]string
}

type ShardedCache struct {
	shards []*shard
}

func NewShardedCache(n int) *ShardedCache {
	sc := &ShardedCache{shards: make([]*shard, n)}
	for i := 0; i < n; i++ {
		sc.shards[i] = &shard{data: make(map[string]string)}
	}
	return sc
}

func (c *ShardedCache) getShard(key string) *shard {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return c.shards[int(h.Sum32())%len(c.shards)]
}

func (c *ShardedCache) Set(key, val string) {
	s := c.getShard(key)
	s.mu.Lock()
	s.data[key] = val
	s.mu.Unlock()
}

func (c *ShardedCache) Get(key string) (string, bool) {
	s := c.getShard(key)
	s.mu.RLock()
	v, ok := s.data[key]
	s.mu.RUnlock()
	return v, ok
}
