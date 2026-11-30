# Connection Pooling Optimization

- HTTP Client: `MaxIdleConnsPerHost` বাড়ান (ডিফল্ট ২ খুব কম!) এবং সবসময় `resp.Body` ড্রেন করে `Close()` করুন।
- SQL DB: `SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime` টিউন করুন (`MaxOpen <= DB max_connections / pod_count`)।
- gRPC: একটি দীর্ঘস্থায়ী `grpc.ClientConn` (HTTP/2 multiplexed) শেয়ার করুন।
