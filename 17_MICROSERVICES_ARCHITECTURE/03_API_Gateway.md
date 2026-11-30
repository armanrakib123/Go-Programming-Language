# API Gateway — ক্লায়েন্ট ও মাইক্রোসার্ভিসের মধ্যবর্তী ফ্রন্ট ডোর

API Gateway-এর মূল দায়িত্ব:
- TLS Termination, Authentication (JWT verification), Rate Limiting
- Request Routing (`/users/*` -> user-svc, `/orders/*` -> order-svc)
- Response Aggregation (BFF - Backend for Frontend) ও Circuit Breaking
- জনপ্রিয় টুলস: Envoy, Kong, NGINX, AWS API Gateway, এবং Go-তে `httputil.NewSingleHostReverseProxy`।
