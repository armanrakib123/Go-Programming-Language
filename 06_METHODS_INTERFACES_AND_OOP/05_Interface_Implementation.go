//go:build ignore

// ============================================================================
// বিষয়: ইন্টারফেস ইমপ্লিমেন্টেশন ও Compile-Time Compliance Check
// ============================================================================
// (a) কী এবং কেন:
//     Go-তে `implements` কীওয়ার্ড নেই। কোনো টাইপ ইন্টারফেসের সব মেথড ইমপ্লিমেন্ট করলে
//     তা স্বয়ংক্রিয়ভাবে ইন্টারফেসটিকে সন্তুষ্ট করে।
//     কিন্তু বড় প্রজেক্টে কেউ যদি ইন্টারফেস বা struct বদলে ফেলে, তাহলে যেন অন্য কোনো
//     ফাইলে রানটাইম/দূরের এররের বদলে এই ফাইলেই কম্পাইল টাইমে এরর ধরা পড়ে, সেজন্য
//     **Compile-Time Interface Guard** ব্যবহার করা হয়!
//
// (b) প্রোডাকশন প্যাটার্ন (Standard Library ও Google কোডে সর্বত্র দেখা যায়):
//     `var _ MyInterface = (*MyStruct)(nil)`
//     এটি মেমোরিতে কোনো জায়গা খরচ করে না (zero runtime cost), শুধু কম্পাইলারকে
//     নিশ্চিত করতে বলে যে `*MyStruct` সত্যিই `MyInterface` ইমপ্লিমেন্ট করেছে।
//
// রান করার কমান্ড: go run 06_METHODS_INTERFACES_AND_OOP/05_Interface_Implementation.go
// ============================================================================

package main

import (
	"fmt"
	"io"
)

type MemoryStore struct {
	data []byte
	pos  int
}

// Read হলো `io.Reader` ইন্টারফেসের একমাত্র মেথড।
func (m *MemoryStore) Read(p []byte) (int, error) {
	if m.pos >= len(m.data) {
		return 0, io.EOF
	}
	n := copy(p, m.data[m.pos:])
	m.pos += n
	return n, nil
}

// Close হলো `io.Closer` ইন্টারফেসের মেথড।
func (m *MemoryStore) Close() error {
	m.data = nil
	m.pos = 0
	return nil
}

// Compile-time Interface Compliance Checks!
// যদি MemoryStore-এ Read বা Close মেথডের সিগনেচার ভুল হয়, এখানেই কম্পাইল এরর দেবে।
var (
	_ io.Reader     = (*MemoryStore)(nil)
	_ io.Closer     = (*MemoryStore)(nil)
	_ io.ReadCloser = (*MemoryStore)(nil)
)

func main() {
	store := &MemoryStore{data: []byte("Go Interface Compliance Verified!")}
	buf := make([]byte, 64)
	n, err := store.Read(buf)
	fmt.Printf("পড়া হলো %d বাইট (%v): %q\n", n, err, string(buf[:n]))
	_ = store.Close()
}
