//go:build ignore

package main

// ============================================================================
// বিষয়: TCP Server (`net.Listen` + Per-Connection Goroutine Echo Server)
// ============================================================================
// (ক) কী এবং কেন:
// Go-এর netpoller (epoll/kqueue/IOCP) ব্লকিং কোড স্টাইলেই লক্ষ লক্ষ concurrent
// TCP কানেকশন সামলায়, যেখানে প্রতিটি কানেকশনে একটি হালকা goroutine চলে।
// এখানে সেলফ-টেস্টের জন্য ephemeral port (`127.0.0.1:0`) ব্যবহার করা হয়েছে।
//
// (গ) রান করার কমান্ড:
// go run 12_ASYNC_AND_NETWORK_PROGRAMMING/02_TCP_Server.go
// ============================================================================

import (
	"bufio"
	"fmt"
	"net"
	"sync"
)

func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	defer ln.Close()
	fmt.Println("TCP Server চলছে:", ln.Addr())

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		line, _ := bufio.NewReader(conn).ReadString('\n')
		_, _ = conn.Write([]byte("ECHO: " + line))
	}()

	// Self-test client
	c, _ := net.Dial("tcp", ln.Addr().String())
	_, _ = c.Write([]byte("হ্যালো TCP সার্ভার\n"))
	reply, _ := bufio.NewReader(c).ReadString('\n')
	_ = c.Close()
	fmt.Print("সার্ভার উত্তর:", reply)
	wg.Wait()
}
