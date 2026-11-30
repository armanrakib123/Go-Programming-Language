# Load Balancer Implementation in Go (`httputil.ReverseProxy` + Health Checks)

Go স্ট্যান্ডার্ড লাইব্রেরির `net/http/httputil.NewSingleHostReverseProxy` দিয়ে কয়েক লাইনেই L7 লোড ব্যালেন্সার তৈরি করা যায়।
টেস্ট রান: `go test -v ./24_CLOUD_NATIVE_AND_DEVOPS/07_Load_Balancer`
