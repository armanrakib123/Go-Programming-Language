//go:build ignore

package main

// ============================================================================
// বিষয়: HTTP Client (কখনো `http.DefaultClient` ব্যবহার করবেন না!)
// ============================================================================
// (খ) FAANG ইন্টারভিউ টিপস:
// `http.Get()` বা `http.DefaultClient`-এর কোনো ডিফল্ট Timeout নেই! প্রোডাকশনে
// সবসময় নিজের `&http.Client{Timeout: 5 * time.Second}` তৈরি করুন এবং অবশ্যই
// `defer resp.Body.Close()` লিখুন, নইলে TCP কানেকশন লিক হবে!
//
// (গ) রান করার কমান্ড:
// go run 12_ASYNC_AND_NETWORK_PROGRAMMING/05_HTTP_Client.go
// ============================================================================

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"
)

func main() {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, `{"status":"healthy"}`)
	}))
	defer ts.Close()

	client := &http.Client{Timeout: 3 * time.Second}
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, ts.URL, nil)
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("Status=%d Body=%s\n", resp.StatusCode, body)
}
