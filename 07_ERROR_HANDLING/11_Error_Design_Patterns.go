//go:build ignore

package main

// ============================================================================
// বিষয়: Error Design Patterns (Opaque Errors & Error-Writer / ErrSticky)
// ============================================================================
// (ক) কী এবং কেন:
// Dave Cheney-এর ২টি জনপ্রিয় Go error pattern:
//   ১. **Behaviour-based errors** (`Temporary() bool`) — টাইপ না জেনেই আচরণ চেক করা।
//   ২. **Sticky error writer** (`errWriter` প্যাটার্ন, যেমন `bufio.Writer`) — বারবার
//      `if err != nil` না লিখে অবজেক্টের ভেতর প্রথম error রেখে শেষে একবার চেক করা।
//
// (গ) রান করার কমান্ড:
// go run 07_ERROR_HANDLING/11_Error_Design_Patterns.go
// ============================================================================

import (
	"bytes"
	"fmt"
)

type safeWriter struct {
	buf bytes.Buffer
	err error
}

func (w *safeWriter) write(s string) {
	if w.err != nil {
		return // প্রথম error এলেই পরের লেখা স্কিপ করে
	}
	_, w.err = w.buf.WriteString(s)
}

func main() {
	sw := &safeWriter{}
	sw.write("Line 1\n")
	sw.write("Line 2\n")
	sw.write("Line 3")
	if sw.err != nil {
		fmt.Println("Write failed:", sw.err)
		return
	}
	fmt.Println("Output:\n" + sw.buf.String())
}
