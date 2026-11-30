//go:build ignore

package main

// ============================================================================
// বিষয়: HTTP Server (Production `http.Server` Timeouts + Graceful Shutdown)
// ============================================================================
// (ক) কী এবং কেন:
// `http.ListenAndServe` ব্যবহার না করে `ReadHeaderTimeout`, `ReadTimeout`,
// `WriteTimeout`, এবং `IdleTimeout` সহ `http.Server` কনফিগার করলে
// Slowloris DoS আক্রমণ থেকে সার্ভার নিরাপদ থাকে।
//
// (গ) রান করার কমান্ড:
// go run 12_ASYNC_AND_NETWORK_PROGRAMMING/06_HTTP_Server.go
// ============================================================================

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("pong"))
	})

	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 2 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() { _ = srv.Serve(ln) }()

	resp, _ := http.Get("http://" + ln.Addr().String() + "/ping")
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	fmt.Println("Response:", string(b))

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
