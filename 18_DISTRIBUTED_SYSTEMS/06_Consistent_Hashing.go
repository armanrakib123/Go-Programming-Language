//go:build ignore

package main

// ============================================================================
// বিষয়: Consistent Hashing Ring (Virtual Nodes সহ — স্কেলেবল ক্যাশ/শার্ডিং)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 18_DISTRIBUTED_SYSTEMS/06_Consistent_Hashing.go
// ============================================================================

import (
	"fmt"
	"hash/crc32"
	"slices"
	"sort"
	"strconv"
)

type HashRing struct {
	replicas int
	keys     []uint32
	ring     map[uint32]string
}

func NewHashRing(replicas int) *HashRing {
	return &HashRing{replicas: replicas, ring: make(map[uint32]string)}
}

func (h *HashRing) AddNode(node string) {
	for i := 0; i < h.replicas; i++ {
		hash := crc32.ChecksumIEEE([]byte(node + "#" + strconv.Itoa(i)))
		h.keys = append(h.keys, hash)
		h.ring[hash] = node
	}
	slices.Sort(h.keys)
}

func (h *HashRing) GetNode(key string) string {
	if len(h.keys) == 0 {
		return ""
	}
	hash := crc32.ChecksumIEEE([]byte(key))
	idx := sort.Search(len(h.keys), func(i int) bool { return h.keys[i] >= hash })
	if idx == len(h.keys) {
		idx = 0 // Wrap around the ring
	}
	return h.ring[h.keys[idx]]
}

func main() {
	hr := NewHashRing(50)
	hr.AddNode("cache-node-A")
	hr.AddNode("cache-node-B")
	hr.AddNode("cache-node-C")

	for _, k := range []string{"user:101", "user:202", "order:999", "session:xyz"} {
		fmt.Printf("%-14s -> %s\n", k, hr.GetNode(k))
	}
}
