package kafkademo

import (
	"hash/fnv"
	"sync"
)

// PartitionedLog Kafka-র Topic/Partition ও Offset ধারণা সিমুলেট করে।
type PartitionedLog struct {
	mu         sync.Mutex
	partitions [][]string
}

func NewPartitionedLog(numPartitions int) *PartitionedLog {
	return &PartitionedLog{partitions: make([][]string, numPartitions)}
}

func (p *PartitionedLog) Append(key, value string) (partition int, offset int) {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	part := int(h.Sum32()) % len(p.partitions)

	p.mu.Lock()
	defer p.mu.Unlock()
	offset = len(p.partitions[part])
	p.partitions[part] = append(p.partitions[part], value)
	return part, offset
}
