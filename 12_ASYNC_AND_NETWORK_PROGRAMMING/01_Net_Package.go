//go:build ignore

package main

// ============================================================================
// বিষয়: `net` প্যাকেজ (IP Parsing, CIDR, ও In-Memory `net.Pipe`)
// ============================================================================
// (ক) কী এবং কেন:
// `net` প্যাকেজ TCP, UDP, Unix Domain Socket, IP ও DNS-এর ভিত্তি।
// `net.Pipe()` মেমরির ভেতর পূর্ণাঙ্গ synchronous network connection দেয়—ইউনিট
// টেস্টের জন্য সোনার খনি!
//
// (গ) রান করার কমান্ড:
// go run 12_ASYNC_AND_NETWORK_PROGRAMMING/01_Net_Package.go
// ============================================================================

import (
	"fmt"
	"io"
	"net"
)

func main() {
	ip, ipNet, _ := net.ParseCIDR("10.24.0.15/16")
	fmt.Printf("IP=%s, Network=%s, Contains(10.24.99.1)=%v\n",
		ip, ipNet, ipNet.Contains(net.ParseIP("10.24.99.1")))

	client, server := net.Pipe()
	go func() {
		defer server.Close()
		_, _ = server.Write([]byte("PING from net.Pipe"))
	}()
	msg, _ := io.ReadAll(client)
	_ = client.Close()
	fmt.Println("Received:", string(msg))
}
