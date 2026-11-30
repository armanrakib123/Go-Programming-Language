//go:build ignore

// ============================================================================
// বিষয়: sync.RWMutex — Read-Heavy সিস্টেমে Multiple Readers, Single Writer
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/12_RWMutex.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - সাধারণ `sync.Mutex`-এ দুটি goroutine কেবল *পড়তে* (read) চাইলেও একে
//      অপরকে ব্লক করে। কিন্তু Read-heavy সিস্টেমে (যেমন In-memory Cache, Config
//      Store — ৯৫% read, ৫% write) এটি performance নষ্ট করে।
//    - `sync.RWMutex` একই সাথে অসংখ্য Reader-কে `RLock()` নিতে দেয়, তবে কোনো
//      Writer `Lock()` চাইলে সে একা ঢোকে (কোনো reader বা writer থাকতে পারবে না)।
//
// ২. কীভাবে কাজ করে:
//    - Reader: `mu.RLock()` এবং `defer mu.RUnlock()`
//    - Writer: `mu.Lock()` এবং `defer mu.Unlock()`
//    - Go-এর `RWMutex` writer starvation প্রতিরোধ করে: কোনো writer `Lock()`-এর
//      জন্য অপেক্ষা করলে নতুন আসা reader-দের তার পেছনে লাইনে দাঁড় করিয়ে দেয়।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - সতর্কতা: `RLock()` ধরে রাখা অবস্থায় কখনোই `Lock()` বা পুনরায় `RLock()`
//      নেবেন না (যদি মাঝখানে কোনো writer wait করে, তাহলে recursive `RLock()`
//      deadlock তৈরি করবে!)।
//    - Write যদি খুব বেশি হয় (যেমন ৫০%+), তবে `Mutex` `RWMutex`-এর চেয়ে দ্রুততর
//      কারণ `RWMutex`-এর atomic bookkeeping overhead একটু বেশি।

package main

import (
	"fmt"
	"sync"
	"time"
)

// SafeCache একটি thread-safe key-value cache।
type SafeCache struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewSafeCache() *SafeCache {
	return &SafeCache{data: make(map[string]string)}
}

func (c *SafeCache) Get(key string) (string, bool) {
	c.mu.RLock() // একাধিক reader একসাথে ঢুকতে পারবে
	defer c.mu.RUnlock()
	v, ok := c.data[key]
	return v, ok
}

func (c *SafeCache) Set(key, val string) {
	c.mu.Lock() // Exclusive lock — শুধু ১ জন writer
	defer c.mu.Unlock()
	c.data[key] = val
}

func main() {
	fmt.Println("=== sync.RWMutex ডেমো (Read-Heavy Cache) ===")

	cache := NewSafeCache()
	cache.Set("version", "v1.0.0")

	var wg sync.WaitGroup

	// ১০টি Concurrent Reader
	for r := 1; r <= 10; r++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for range 3 {
				v, _ := cache.Get("version")
				_ = v
				time.Sleep(5 * time.Millisecond)
			}
			fmt.Printf("  [Reader #%d] পড়া সম্পন্ন\n", id)
		}(r)
	}

	// ১টি Writer মাঝখানে আপডেট করবে
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(10 * time.Millisecond)
		cache.Set("version", "v2.0.0")
		fmt.Println("  [Writer] version আপডেট করে v2.0.0 করেছে!")
	}()

	wg.Wait()
	finalVer, _ := cache.Get("version")
	fmt.Println("সর্বশেষ ভার্সন:", finalVer)
}
