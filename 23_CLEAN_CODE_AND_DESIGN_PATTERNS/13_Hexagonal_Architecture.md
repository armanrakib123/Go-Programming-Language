# Hexagonal Architecture (Ports & Adapters)

- **Core Domain (ভেতরের হেক্সাগন):** কেবল পিওর Go স্ট্রাক্ট ও বিজনেস লজিক—কোনো HTTP বা SQL ইম্পোর্ট নেই!
- **Ports:** Inbound interfaces (`OrderUseCase`) এবং Outbound interfaces (`OrderRepository`, `PaymentClient`)।
- **Adapters:** বাইরের দুনিয়া (REST Handler, gRPC Server, Postgres Adapter, Kafka Adapter) পোর্টের সাথে যুক্ত হয়।
- **সুবিধা:** Postgres থেকে DynamoDB-তে গেলেও কোর বিজনেস লজিকে এক লাইনও বদলাতে হয় না!
