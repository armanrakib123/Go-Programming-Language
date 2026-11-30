package discovery

import (
	"sync"
	"time"
)

type Instance struct {
	ID       string
	Addr     string
	LastSeen time.Time
}

type Registry struct {
	mu       sync.RWMutex
	ttl      time.Duration
	services map[string]map[string]Instance
}

func NewRegistry(ttl time.Duration) *Registry {
	return &Registry{ttl: ttl, services: make(map[string]map[string]Instance)}
}

func (r *Registry) Register(service, id, addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.services[service] == nil {
		r.services[service] = make(map[string]Instance)
	}
	r.services[service][id] = Instance{ID: id, Addr: addr, LastSeen: time.Now()}
}

func (r *Registry) Healthy(service string) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	now := time.Now()
	var addrs []string
	for _, inst := range r.services[service] {
		if now.Sub(inst.LastSeen) <= r.ttl {
			addrs = append(addrs, inst.Addr)
		}
	}
	return addrs
}
