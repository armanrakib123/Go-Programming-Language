//go:build ignore

package main

// ============================================================================
// বিষয়: Decorator Pattern (কোর আচরণ না বদলে Logging/Caching যোগ করা)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 23_CLEAN_CODE_AND_DESIGN_PATTERNS/09_Decorator_Pattern.go
// ============================================================================

import "fmt"

type Fetcher interface{ Fetch(key string) string }
type DBFetcher struct{}

func (DBFetcher) Fetch(k string) string { return "db_val(" + k + ")" }

type CachingFetcher struct {
	next  Fetcher
	cache map[string]string
}

func (c *CachingFetcher) Fetch(k string) string {
	if v, ok := c.cache[k]; ok {
		return v + " [CACHE HIT]"
	}
	v := c.next.Fetch(k)
	c.cache[k] = v
	return v
}

func main() {
	f := &CachingFetcher{next: DBFetcher{}, cache: make(map[string]string)}
	fmt.Println(f.Fetch("user:1"))
	fmt.Println(f.Fetch("user:1"))
}
