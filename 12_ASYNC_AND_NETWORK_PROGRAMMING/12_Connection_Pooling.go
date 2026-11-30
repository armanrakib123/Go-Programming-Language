//go:build ignore

package main

// ============================================================================
// বিষয়: HTTP Connection Pooling (`http.Transport` টিউনিং)
// ============================================================================
// (খ) FAANG ইন্টারভিউ টিপস:
// Go-এর `http.DefaultTransport`-এ `MaxIdleConnsPerHost` মাত্র **2**! মাইক্রোসার্ভিসে
// একই ডাউনস্ট্রিম সার্ভিসে ১০০০ QPS কল করলে প্রতিবার নতুন TCP+TLS হ্যান্ডশেক হয়ে
// TIME_WAIT পোর্ট ফুরিয়ে যায়। তাই সবসময় `MaxIdleConnsPerHost: 100` সেট করুন ও
// `resp.Body` পুরো পড়ে (`io.Copy(io.Discard, resp.Body)`) Close করুন!
//
// (গ) রান করার কমান্ড:
// go run 12_ASYNC_AND_NETWORK_PROGRAMMING/12_Connection_Pooling.go
// ============================================================================

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"
)

func main() {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("pooled-ok"))
	}))
	defer ts.Close()

	tr := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100, // অত্যন্ত জরুরি প্রোডাকশন সেটিং!
		IdleConnTimeout:     90 * time.Second,
	}
	client := &http.Client{Transport: tr, Timeout: 5 * time.Second}

	for i := 0; i < 3; i++ {
		resp, _ := client.Get(ts.URL)
		_, _ = io.Copy(io.Discard, resp.Body) // কানেকশন reuse-এর জন্য ড্রেন করা জরুরি
		_ = resp.Body.Close()
	}
	fmt.Println("৩টি রিকোয়েস্ট একই পুলড TCP কানেকশনে সম্পন্ন হয়েছে।")
}
