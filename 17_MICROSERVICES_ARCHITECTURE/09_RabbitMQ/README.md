# RabbitMQ in Go (`rabbitmq/amqp091-go`)

RabbitMQ হলো স্মার্ট রাউটিং ব্রোকার (AMQP 0-9-1):
- **Exchanges:** `Direct`, `Fanout`, `Topic` (wildcard routing যেমন `order.*.paid`), `Headers`।
- **Ack / Nack:** কনজিউমার কাজ শেষ করে `Ack` না করা পর্যন্ত মেসেজ কিউ থেকে মুছে না; ব্যর্থ হলে `Nack` দিয়ে DLQ-তে পাঠানো যায়।
টেস্ট রান: `go test -v ./17_MICROSERVICES_ARCHITECTURE/09_RabbitMQ`
