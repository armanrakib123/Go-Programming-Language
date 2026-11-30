# Goroutine Profiling (`/debug/pprof/goroutine?debug=2`)

প্রোডাকশনে মেমরি ধীরে ধীরে বাড়লে `/debug/pprof/goroutine?debug=2` ডাম্প নিয়ে দেখুন কোন ফাংশন লাইনে হাজার হাজার goroutine `chan send` বা `select`-এ আটকে আছে!
টেস্ট রান: `go test -v ./22_DEBUGGING_AND_PROFILING/07_Goroutine_Profiling`
