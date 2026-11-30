//go:build ignore

package main

// ============================================================================
// বিষয়: Functional Options Pattern (Rob Pike / Dave Cheney Go Idiom)
// ============================================================================
// (ক) কী এবং কেন:
// Go-তে default parameter না থাকায় `NewServer(addr, WithTimeout(5s), WithTLS())`
// হলো সবচেয়ে পরিষ্কার, ভবিষ্যৎ-বান্ধব কনফিগারেশন প্যাটার্ন (gRPC, Zap-এ ব্যবহৃত)।
//
// (গ) রান করার কমান্ড:
// go run 23_CLEAN_CODE_AND_DESIGN_PATTERNS/12_Options_Pattern.go
// ============================================================================

import (
	"fmt"
	"time"
)

type Server struct {
	addr    string
	timeout time.Duration
	maxConn int
}

type Option func(*Server)

func WithTimeout(d time.Duration) Option { return func(s *Server) { s.timeout = d } }
func WithMaxConn(n int) Option           { return func(s *Server) { s.maxConn = n } }

func NewServer(addr string, opts ...Option) *Server {
	s := &Server{addr: addr, timeout: 10 * time.Second, maxConn: 100}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func main() {
	srv := NewServer(":8080", WithTimeout(3*time.Second), WithMaxConn(500))
	fmt.Printf("Server: %+v\n", *srv)
}
