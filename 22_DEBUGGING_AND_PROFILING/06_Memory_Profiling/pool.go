package memprof

import "sync"

var bufPool = sync.Pool{
	New: func() any { b := make([]byte, 0, 256); return &b },
}

func FormatWithPool(s string) string {
	bp := bufPool.Get().(*[]byte)
	b := (*bp)[:0]
	b = append(b, "MSG:"...)
	b = append(b, s...)
	res := string(b)
	*bp = b
	bufPool.Put(bp)
	return res
}
