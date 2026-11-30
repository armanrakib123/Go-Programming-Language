//go:build ignore

package main

// ============================================================================
// বিষয়: DNS Resolution (`net.Resolver` ও Custom Lookup)
// ============================================================================
// (ক) কী এবং কেন:
// Pure Go DNS resolver (`net.DefaultResolver`) CGO ছাড়াই non-blocking
// goroutine-এ DNS লুকআপ চালায়। কন্টেইনারে অফলাইন-নিরাপদ localhost লুকআপ দেখানো হলো।
//
// (গ) রান করার কমান্ড:
// go run 12_ASYNC_AND_NETWORK_PROGRAMMING/11_DNS.go
// ============================================================================

import (
	"context"
	"fmt"
	"net"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	ips, err := net.DefaultResolver.LookupIP(ctx, "ip", "localhost")
	fmt.Println("localhost IPs:", ips, "err:", err)
}
