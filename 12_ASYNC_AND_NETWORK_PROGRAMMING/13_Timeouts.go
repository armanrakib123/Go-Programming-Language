//go:build ignore

package main

// ============================================================================
// বিষয়: Network Timeouts (Dial, TLS, ResponseHeader ও Context Timeout)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 12_ASYNC_AND_NETWORK_PROGRAMMING/13_Timeouts.go
// ============================================================================

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"time"
)

func main() {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(80 * time.Millisecond)
		_, _ = w.Write([]byte("slow response"))
	}))
	defer ts.Close()

	client := &http.Client{
		Transport: &http.Transport{
			DialContext:           (&net.Dialer{Timeout: time.Second}).DialContext,
			ResponseHeaderTimeout: 30 * time.Millisecond,
		},
	}

	_, err := client.Get(ts.URL)
	fmt.Println("Timeout triggered?", err != nil, "| ContextDeadline?", errors.Is(err, context.DeadlineExceeded), "| err:", err)
}
