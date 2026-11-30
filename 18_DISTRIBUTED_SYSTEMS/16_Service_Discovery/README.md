# Service Discovery — Heartbeat TTL ভিত্তিক Service Registry

সার্ভিস ইনস্ট্যান্স চালু হলে রেজিস্ট্রিতে `Register` করে এবং প্রতি কয়েক সেকেন্ডে `Heartbeat` পাঠায়। TTL পার হলেই মৃত ইনস্ট্যান্স তালিকা থেকে বাদ পড়ে!
টেস্ট রান: `go test -v ./18_DISTRIBUTED_SYSTEMS/16_Service_Discovery`
