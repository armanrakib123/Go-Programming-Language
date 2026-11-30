# gRPC in Go (`google.golang.org/grpc`)

gRPC Google-এর তৈরি হাই-পারফরম্যান্স RPC ফ্রেমওয়ার্ক যা **HTTP/2** এবং **Protocol Buffers** ব্যবহার করে।
- ৪ ধরনের স্ট্রিমিং: Unary, Server Streaming, Client Streaming, Bidirectional Streaming।
- ডেডলাইন প্রপাগেশন (`context.WithTimeout`) নেটওয়ার্কের ওপারেও অটোমেটিক যায়!
এই প্যাকেজে Go stdlib `net/rpc` দিয়ে একটি সম্পূর্ণ ইন-প্রসেস RPC সার্ভার-ক্লায়েন্ট টেস্টসহ দেওয়া হয়েছে।
টেস্ট রান: `go test -v ./17_MICROSERVICES_ARCHITECTURE/05_gRPC`
