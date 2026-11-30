//go:build ignore

package main

// ============================================================================
// বিষয়: Network Programming অনুশীলনী (Concurrent TCP Port / Service Health Prober)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 12_ASYNC_AND_NETWORK_PROGRAMMING/15_Network_Exercises.go
// ============================================================================

import (
	"fmt"
	"net"
	"sync"
	"time"
)

func probeAddr(addr string) bool {
	c, err := net.DialTimeout("tcp", addr, 150*time.Millisecond)
	if err != nil {
		return false
	}
	_ = c.Close()
	return true
}

func main() {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	defer ln.Close()
	go func() {
		if c, err := ln.Accept(); err == nil {
			_ = c.Close()
		}
	}()

	targets := []string{ln.Addr().String(), "127.0.0.1:1"}
	var wg sync.WaitGroup
	for _, t := range targets {
		wg.Add(1)
		go func(addr string) {
			defer wg.Done()
			fmt.Printf("Target %-20s -> Up=%v\n", addr, probeAddr(addr))
		}(t)
	}
	wg.Wait()
}
