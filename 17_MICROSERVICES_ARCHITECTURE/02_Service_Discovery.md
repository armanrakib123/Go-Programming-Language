# Service Discovery — ডাইনামিক IP-তে সার্ভিস খুঁজে পাওয়া

Kubernetes ও ক্লাউডে Pod-এর IP ক্ষণস্থায়ী। Service Discovery ২ ভাবে হয়:
1. **Client-side Discovery:** সার্ভিসগুলো Consul/Etcd-এ রেজিস্টার করে; ক্লায়েন্ট লিস্ট এনে নিজে Load Balance করে (যেমন gRPC client-side LB)।
2. **Server-side Discovery (সবচেয়ে প্রচলিত):** Kubernetes `Service` (kube-proxy / CoreDNS) বা Envoy/ALB—ক্লায়েন্ট কেবল `http://order-service:8080` কল করে।
