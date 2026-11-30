//go:build ignore

package main

// ============================================================================
// বিষয়: UDP Communication (`net.ListenPacket` — Connectionless ও দ্রুত)
// ============================================================================
// (ক) কী এবং কেন:
// গেমিং, VoIP, DNS এবং মেট্রিক্স কালেকশন (StatsD)-এ TCP হ্যান্ডশেক ছাড়াই
// অতি কম ল্যাটেন্সিতে ডেটা পাঠাতে UDP ব্যবহৃত হয়।
//
// (গ) রান করার কমান্ড:
// go run 12_ASYNC_AND_NETWORK_PROGRAMMING/04_UDP_Communication.go
// ============================================================================

import (
	"fmt"
	"net"
)

func main() {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	defer pc.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 1024)
		n, addr, _ := pc.ReadFrom(buf)
		fmt.Printf("UDP Server পেল %q ফ্রম %s\n", string(buf[:n]), addr)
	}()

	client, _ := net.Dial("udp", pc.LocalAddr().String())
	_, _ = client.Write([]byte("metric:cpu=42%"))
	_ = client.Close()
	<-done
}
