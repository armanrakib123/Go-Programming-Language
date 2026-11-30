# LLD Problem 03: Thread-Safe O(1) Generic LRU Cache

`map[K]*list.Element` + `container/list` Doubly Linked List ব্যবহার করে `Get` ও `Put` উভয়ই **$O(1)$** সময়ে এবং `sync.Mutex` দিয়ে থ্রেড-সেফ!
টেস্ট রান: `go test -v ./29_LOW_LEVEL_SYSTEM_DESIGN/11_LRU_Cache`
