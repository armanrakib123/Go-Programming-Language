# Distributed Tracing Context Propagation (`traceparent` & Correlation ID)

মাইক্রোসার্ভিস চেনে প্রতিটি ইনকামিং রিকোয়েস্ট থেকে `X-Correlation-ID` / `traceparent` পড়ে `context.Context`-এ রেখে ডাউনস্ট্রিম HTTP/gRPC কলে পাঠাতে হয়।
টেস্ট রান: `go test -v ./25_OBSERVABILITY_AND_MONITORING/10_Distributed_Tracing`
