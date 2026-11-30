//go:build ignore

// ============================================================================
// বিষয়: sync.Once — Exactly-Once Initialization (Singleton প্যাটার্ন)
// রান করার কমান্ড: go run 11_CONCURRENCY_AND_PARALLELISM/13_Once.go
// ============================================================================
//
// ১. কী এবং কেন (What & Why):
//    - প্রোগ্রামে DB connection pool, Config load বা Logger-এর মতো রিসোর্স
//      যতগুলো goroutine থেকেই চাওয়া হোক না কেন, তা যেন ঠিক **একবারই** তৈরি হয়।
//    - `sync.Once` নিশ্চিত করে যে `once.Do(fn)` অসংখ্য concurrent goroutine
//      থেকে কল হলেও `fn` ঠিক একবারই চলবে এবং `fn` শেষ না হওয়া পর্যন্ত অন্য সব
//      caller অপেক্ষা করবে।
//
// ২. কীভাবে কাজ করে:
//    - `sync.Once` ভেতরে atomic flag (`done`) + `sync.Mutex` ব্যবহার করে (fast
//      path-এ কোনো lock লাগে না, শুধু atomic load হয়!)।
//    - Go 1.21+ এ `sync.OnceFunc`, `sync.OnceValue[T]`, `sync.OnceValues[T, E]`
//      যোগ হয়েছে যা কোডকে আরও সংক্ষিপ্ত ও type-safe করে।
//
// ৩. FAANG/Google ইন্টারভিউ টিপস:
//    - প্রশ্ন: "`once.Do(fn)` যদি panic করে, তাহলে কি পরের call-এ `fn` আবার চলবে?"
//      উত্তর: **না!** `sync.Once` মনে করে `fn` সম্পন্ন হয়েছে (even on panic)।
//      তাই error retry করতে চাইলে `sync.Once` নয়, custom mutex + flag ব্যবহার করুন।

package main

import (
	"fmt"
	"sync"
)

type DBConnection struct {
	DSN string
}

var (
	once     sync.Once
	instance *DBConnection
)

// ক্লাসিক sync.Once Singleton প্যাটার্ন
func GetDB() *DBConnection {
	once.Do(func() {
		fmt.Println("  [Init] Database connection তৈরি হচ্ছে (শুধু একবারই চলবে)...")
		instance = &DBConnection{DSN: "postgres://localhost:5432/faang_db"}
	})
	return instance
}

// আধুনিক Go 1.21+ sync.OnceValue[T] প্যাটার্ন
var getConfig = sync.OnceValue(func() map[string]string {
	fmt.Println("  [OnceValue] Config লোড হচ্ছে (শুধু একবারই চলবে)...")
	return map[string]string{"env": "production", "region": "asia-south1"}
})

func main() {
	fmt.Println("=== sync.Once ও sync.OnceValue ডেমো ===")
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			db := GetDB()
			cfg := getConfig()
			fmt.Printf("  [Goroutine #%d] DB=%p, Env=%s\n", id, db, cfg["env"])
		}(i)
	}
	wg.Wait()
}
