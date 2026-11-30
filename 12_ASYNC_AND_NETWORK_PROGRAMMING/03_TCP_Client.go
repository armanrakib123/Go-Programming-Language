//go:build ignore

package main

// ============================================================================
// বিষয়: TCP Client (`net.DialTimeout` ও `SetDeadline`)
// ============================================================================
// (খ) FAANG ইন্টারভিউ টিপস:
// প্রোডাকশনে কখনোই timeout ছাড়া `net.Dial` বা `conn.Read` করবেন না—নইলে
// ধীরগতির নেটওয়ার্কে goroutine অনন্তকাল আটকে থাকবে!
//
// (গ) রান করার কমান্ড:
// go run 12_ASYNC_AND_NETWORK_PROGRAMMING/03_TCP_Client.go
// ============================================================================

import (
	"fmt"
	"io"
	"net"
	"time"
)

func main() {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err == nil {
			_, _ = conn.Write([]byte("READY"))
			_ = conn.Close()
		}
	}()

	conn, err := net.DialTimeout("tcp", ln.Addr().String(), 2*time.Second)
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))

	data, _ := io.ReadAll(conn)
	fmt.Println("TCP Client পেল:", string(data))
}
