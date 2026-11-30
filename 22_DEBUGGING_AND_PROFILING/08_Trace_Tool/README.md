# Trace Tool (`go tool trace`)

`pprof` কেবল CPU কোথায় খরচ হলো তা বলে; কিন্তু **কেন Goroutine-গুলো idle বা blocked বসে আছে** তা দেখায় `go tool trace`:
```bash
go test -trace=trace.out ./22_DEBUGGING_AND_PROFILING/08_Trace_Tool
go tool trace trace.out
```
টেস্ট রান: `go test -v ./22_DEBUGGING_AND_PROFILING/08_Trace_Tool`
