# Distributed Cache — Sharded In-Memory Cache Architecture

বড় ডেটাসেট একটি মেশিনের RAM-এ না ধরলে Consistent Hashing বা Modulo Sharding দিয়ে একাধিক নোডে ভাগ করা হয়। প্রতিটি শর্ডে নিজস্ব `sync.RWMutex` থাকায় লক কনটেনশন কমে যায়!
টেস্ট রান: `go test -v ./18_DISTRIBUTED_SYSTEMS/14_Distributed_Cache`
