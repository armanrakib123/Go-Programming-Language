//go:build ignore

package main

// ============================================================================
// বিষয়: TCP Keep-Alive (Dead Peer শনাক্ত করা ও Idle Connection বাঁচিয়ে রাখা)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 12_ASYNC_AND_NETWORK_PROGRAMMING/14_Keep_Alive.go
// ============================================================================

import (
	"fmt"
	"net"
	"time"
)

func main() {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	defer ln.Close()
	go func() {
		if c, err := ln.Accept(); err == nil {
			_ = c.Close()
		}
	}()

	dialer := &net.Dialer{
		Timeout:   2 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	conn, err := dialer.Dial("tcp", ln.Addr().String())
	if err != nil {
		panic(err)
	}
	_ = conn.Close()
	fmt.Println("TCP KeepAlive configured: 30s")
}
