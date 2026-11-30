# HTTP Fundamentals — প্রোডাকশন ব্যাকএন্ড ইঞ্জিনিয়ারদের জন্য মূল ভিত্তি

1. **HTTP/1.1 vs HTTP/2 vs HTTP/3:**
   - **HTTP/1.1:** টেক্সট প্রোটোকল, প্রতি কানেকশনে একসময়ে ১টি রিকোয়েস্ট (Head-of-Line Blocking)।
   - **HTTP/2:** বাইনারি ফ্রেমিং, এক কানেকশনে **Multiplexing**, Header Compression (HPACK) — gRPC-এর ভিত্তি!
   - **HTTP/3 (QUIC):** UDP-এর ওপর চলে; প্যাকেট লস হলেও কেবল একটি স্ট্রিম আটকায়, পুরো TCP কানেকশন নয়।
2. **Go `net/http`:** কোনো অতিরিক্ত ফ্রেমওয়ার্ক ছাড়াই HTTP/1.1 এবং HTTP/2 স্বয়ংক্রিয়ভাবে সাপোর্ট করে!
3. **Request Lifecycle:** DNS -> TCP/TLS -> Middleware (Auth, Rate Limit, Log) -> Router -> Handler -> Validation -> Service -> DB -> JSON Response।
