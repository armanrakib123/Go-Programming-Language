# TLS Certificates ও mTLS (Mutual TLS)

- **TLS:** ক্লায়েন্ট কেবল সার্ভারের পরিচয় যাচাই করে। ব্রাউজার/মোবাইল ক্লায়েন্টের জন্য Let's Encrypt / ACM সার্টিফিকেট ব্যবহৃত হয়।
- **mTLS (Mutual TLS):** ক্লায়েন্ট ও সার্ভার **দুজনই** একে অপরের X.509 সার্টিফিকেট যাচাই করে! Zero-Trust মাইক্রোসার্ভিসে (Service Mesh: Istio/Envoy বা Go gRPC services) mTLS স্ট্যান্ডার্ড।
- Go-তে ন্যূনতম `MinVersion: tls.VersionTLS12` (উত্তম `tls.VersionTLS13`) সেট করুন।
