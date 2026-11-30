# Service-to-Service Communication (Sync vs Async)

- **Synchronous (REST / gRPC):** তাৎক্ষণিক উত্তর চাইলে (`GetUserProfile`, `CheckInventory`)। ঝুঁকি: Temporal coupling—ডাউনস্ট্রিম ডাউন হলে কলারও আটকায় (Circuit Breaker ও Timeout লাগবে)।
- **Asynchronous (Kafka / RabbitMQ / PubSub):** ইভেন্ট ব্রডকাস্ট (`OrderPlaced` -> Email + Analytics + Warehouse)। সুবিধা: Decoupling, Load leveling, এবং উচ্চ Fault Tolerance।
