# Load Balancing (L4 vs L7, Algorithms & Health Checks)

- **L4 Load Balancer (TCP/UDP):** প্যাকেটের IP/Port দেখে ফরওয়ার্ড করে—অতি দ্রুত (NLB, IPVS)।
- **L7 Load Balancer (HTTP/gRPC):** URL পাথ, হেডার, কুকি দেখে স্মার্ট রাউটিং করে, TLS terminate করে (Envoy, ALB, NGINX)।
- **অ্যালগরিদম:** Round Robin, Weighted Round Robin, **Least Connections** (ভিন্ন সময়ের রিকোয়েস্টে সেরা), **Power of Two Choices (P2C)**, Consistent Hashing (ক্যাশ লোকালিটির জন্য)।
