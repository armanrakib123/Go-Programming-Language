//go:build ignore

package main

// ============================================================================
// বিষয়: WebSockets (RFC 6455 Upgrade Handshake বিশুদ্ধ Go স্ট্যান্ডার্ড লাইব্রেরিতে)
// ============================================================================
// (ক) কী এবং কেন:
// WebSocket শুরু হয় একটি HTTP/1.1 `Upgrade: websocket` রিকোয়েস্ট দিয়ে। সার্ভার
// ক্লায়েন্টের `Sec-WebSocket-Key`-এর সাথে ম্যাজিক GUID `258EAFA5-E914-47DA-95CA-C5AB0DC85B11`
// যোগ করে SHA-1 ও Base64 করে `101 Switching Protocols` পাঠায়।
// (প্রোডাকশনে জনপ্রিয় লাইব্রেরি: `nhooyr.io/websocket` অথবা `gorilla/websocket`)
//
// (গ) রান করার কমান্ড:
// go run 12_ASYNC_AND_NETWORK_PROGRAMMING/09_WebSockets.go
// ============================================================================

import (
	"crypto/sha1"
	"encoding/base64"
	"fmt"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

func computeAcceptKey(clientKey string) string {
	h := sha1.Sum([]byte(clientKey + wsGUID))
	return base64.StdEncoding.EncodeToString(h[:])
}

func main() {
	// RFC 6455 অফিসিয়াল টেস্ট ভেক্টর
	clientKey := "dGhlIHNhbXBsZSBub25jZQ=="
	accept := computeAcceptKey(clientKey)
	fmt.Println("Sec-WebSocket-Accept:", accept)
	fmt.Println("RFC Expected Match? ", accept == "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=")
}
