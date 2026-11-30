# Zero-Copy Techniques in Go

- **`io.Copy` & `sendfile`:** ফাইলের ডেটা ইউজার-স্পেস মেমরিতে না তুলে সরাসরি OS কার্নেল থেকেই TCP সকেটে পাঠানো (`io.Copy(conn, file)` Linux-এ `sendfile(2)` ব্যবহার করে)!
- **`bufio.Reader` / `Writer`:** অসংখ্য ছোট syscall একত্রিত (batch) করে সিস্টেম কল ওভারহেড কমানো।
- **`unsafe.String` / `unsafe.Slice` (সাবধানে!):** কেবল read-only `[]byte -> string` রূপান্তরে কপি এড়াতে।
