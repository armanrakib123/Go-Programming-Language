# Structured Logging — কেন `fmt.Println` নয়?

প্রোডাকশনে প্রতিদিন টেরাবাইট লগ আসে; `fmt.Println("user failed")` গ্রিপ করা কঠিন!
তাই সবসময় **JSON Structured Logging** (`{"level":"ERROR","msg":"payment failed","order_id":"O1","trace_id":"t9"}`) ব্যবহার করুন, যাতে Datadog/ELK/Loki-তে ফিল্ড ধরে সার্চ করা যায়!
টেস্ট রান: `go test -v ./25_OBSERVABILITY_AND_MONITORING/01_Logging`
