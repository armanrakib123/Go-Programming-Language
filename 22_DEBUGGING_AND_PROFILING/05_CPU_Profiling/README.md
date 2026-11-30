# CPU Profiling (`-cpuprofile=cpu.prof` ও Flame Graph বিশ্লেষণ)

```bash
go test -bench=. -cpuprofile=cpu.prof ./22_DEBUGGING_AND_PROFILING/05_CPU_Profiling
go tool pprof -top cpu.prof
```
Flame Graph-এ যে ফাংশন অনুভূমিকভাবে (width) সবচেয়ে চওড়া, সেটিই CPU-এর সবচেয়ে বড় হটস্পট!
টেস্ট রান: `go test -v ./22_DEBUGGING_AND_PROFILING/05_CPU_Profiling`
