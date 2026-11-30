# Distributed Tracing Basics (Trace, Span, Context Propagation)

একটি ইউজার রিকোয়েস্ট ৫টি মাইক্রোসার্ভিস ঘুরলে কোন সার্ভিসে ৮০% সময় নষ্ট হলো তা জানতে **Trace ID** (পুরো রিকোয়েস্ট) ও **Span ID** (প্রতিটি সার্ভিস/DB ধাপ) `traceparent` W3C হেডার দিয়ে পাঠানো হয়!
