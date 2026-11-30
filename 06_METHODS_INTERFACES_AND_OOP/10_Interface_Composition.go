//go:build ignore

package main

// ============================================================================
// বিষয়: Interface Composition (ছোট ছোট ইন্টারফেস জুড়ে বড় ইন্টারফেস তৈরি)
// ============================================================================
// (ক) কী এবং কেন:
// Go-এর জনপ্রিয় প্রবাদ: "The bigger the interface, the weaker the abstraction."
// বড় মনোলিথিক ইন্টারফেসের বদলে Go-তে ১-২টি মেথডওয়ালা ছোট ইন্টারফেস তৈরি করে
// সেগুলো embed করে বড় ইন্টারফেস বানানো হয় (যেমন `io.ReadWriter` = `io.Reader` + `io.Writer`)।
//
// (খ) FAANG ইন্টারভিউ টিপস:
// - এটি SOLID-এর Interface Segregation Principle (ISP)-এর প্রাকৃতিক প্রয়োগ।
// - ফাংশন parameter-এ সবসময় সবচেয়ে ছোট ইন্টারফেস নিন যা আপনার কাজ চালাতে যথেষ্ট।
//
// (গ) রান করার কমান্ড:
// go run 06_METHODS_INTERFACES_AND_OOP/10_Interface_Composition.go
// ============================================================================

import (
	"fmt"
	"strings"
)

type Reader interface {
	Read() string
}

type Writer interface {
	Write(data string)
}

type Closer interface {
	Close()
}

// ইন্টারফেস কম্পোজিশন: ছোট ইন্টারফেস embed করা হয়েছে
type ReadWriteCloser interface {
	Reader
	Writer
	Closer
}

type MemoryBuffer struct {
	buf    strings.Builder
	closed bool
}

func (m *MemoryBuffer) Write(data string) {
	if !m.closed {
		m.buf.WriteString(data)
	}
}

func (m *MemoryBuffer) Read() string {
	return m.buf.String()
}

func (m *MemoryBuffer) Close() {
	m.closed = true
}

// কেবল Reader দরকার হলে পুরো ReadWriteCloser নেওয়ার প্রয়োজন নেই
func printSummary(r Reader) {
	fmt.Println("বাফার কনটেন্ট:", r.Read())
}

func processStream(rwc ReadWriteCloser) {
	defer rwc.Close()
	rwc.Write("Go Interface Composition ")
	rwc.Write("খুবই শক্তিশালী!")
	printSummary(rwc)
}

func main() {
	buf := &MemoryBuffer{}
	processStream(buf)
}
