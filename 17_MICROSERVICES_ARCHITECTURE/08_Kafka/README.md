# Apache Kafka in Go (`segmentio/kafka-go` / `IBM/sarama`)

Kafka হলো Distributed Append-Only Commit Log:
- **Topic & Partitions:** একই `partition_key` (যেমন `order_id`) দিলে সব মেসেজ একই পার্টিশনে গিয়ে **Strict Ordering** পায়!
- **Consumer Group:** একটি পার্টিশন একটি গ্রুপের কেবল একজন কনজিউমার পড়ে।
- **Replayability:** Offset পিছিয়ে দিয়ে পুরোনো ইভেন্ট পুনরায় পড়া যায়।
টেস্ট রান: `go test -v ./17_MICROSERVICES_ARCHITECTURE/08_Kafka`
