# Go Language Design Philosophy (কেন Google Go বানিয়েছিল?)

Rob Pike, Ken Thompson ও Robert Griesemer ২০০৭ সালে Google-এ C++ বিল্ড টাইম ও জটিলতা দূর করতে Go তৈরি করেন:
1. **Fast Compilation:** লাখ লাখ লাইনের প্রজেক্ট কয়েক সেকেন্ডে কম্পাইল হয়।
2. **Simplicity & Orthogonality:** মাত্র ২৫টি keyword; প্রতিটি ফিচার আলাদা ও পরিষ্কার।
3. **Backward Compatibility Promise (Go 1 Guarantee):** ২০১২ সালে লেখা Go 1.0 কোড আজকের Go 1.26-এও কম্পাইল হয়!
4. **Go বনাম Rust:** Web backends, Cloud infrastructure (Docker, K8s, Etcd, Terraform) ও Distributed Services-এ Go-এর ডেভেলপমেন্ট স্পিড অপরাজেয়; আর Kernel, Embedded, ও Zero-GC ultra-low-latency সিস্টেমে Rust অনন্য। দুই ভাষা একে অপরের পরিপূরক!
