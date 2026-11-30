//go:build ignore

package main

// ============================================================================
// বিষয়: TLS ও HTTPS (`crypto/tls` + ইন-মেমরি Self-Signed Certificate + TLS 1.3)
// ============================================================================
// (ক) কী এবং কেন:
// প্রোডাকশনে সব ট্রাফিক TLS 1.2/1.3 দিয়ে এনক্রিপ্ট করা বাধ্যতামূলক। এই ফাইলে
// রানটাইমে ECDSA সার্টিফিকেট বানিয়ে একটি লোকাল HTTPS সার্ভার ও ক্লায়েন্ট চালানো হয়েছে।
//
// (গ) রান করার কমান্ড:
// go run 12_ASYNC_AND_NETWORK_PROGRAMMING/10_TLS_HTTPS.go
// ============================================================================

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"time"
)

func generateTestCert() tls.Certificate {
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		NotBefore:    time.Now().Add(-time.Minute),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, _ := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &priv.PublicKey, priv)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: priv}
}

func main() {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "TLS Version: %x", r.TLS.Version)
	}))
	srv.TLS = &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{generateTestCert()},
	}
	srv.StartTLS()
	defer srv.Close()

	client := srv.Client() // srv.Client()-এ test cert trust করা থাকে
	resp, _ := client.Get(srv.URL)
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Println("HTTPS Response:", string(body), "(0x304 = TLS 1.3)")
}
