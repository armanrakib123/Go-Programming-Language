# Problem Solving Templates (Competitive Programming & Interview Ready Go Templates)

Go-তে CP করার গোল্ডেন রুল:
- `fmt.Scan` ধীর! সবসময় `bufio.NewReaderSize(os.Stdin, 1<<20)` এবং `bufio.NewWriterSize(os.Stdout, 1<<20)` ব্যবহার করুন (`defer out.Flush()`)।
- এই প্যাকেজে Generic MinHeap, Fenwick Tree (BIT), এবং Binary Search টেমপ্লেট দেওয়া আছে।
টেস্ট রান: `go test -v ./37_GOOGLE_FAANG_CODING_INTERVIEWS/09_Problem_Solving_Templates`
