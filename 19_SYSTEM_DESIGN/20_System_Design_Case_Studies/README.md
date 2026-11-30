# FAANG System Design Case Studies (বাংলা ব্লুপ্রিন্ট)

## ১. URL Shortener (TinyURL / bit.ly)
- **Scale:** ১০০M নতুন URL/মাস (~40 Write QPS, ~4,000 Read QPS)।
- **Key Generation:** Base62 (`0-9a-zA-Z`) ৭ অক্ষর = $62^7 \approx 3.5 \text{ Trillion}$ ইউনিক URL! Counter/Snowflake ID বা Pre-generated Key Generation Service (KGS) ব্যবহার করলে collision হয় না।
- **Read Path:** CDN / Redis Cache (`80/20` নিয়ম) -> DB Read Replica -> `302 Found` (analytics ট্র্যাকিং চাইলে) বা `301 Moved Permanently` (ব্রাউজার ক্যাশ চাইলে)।

## ২. Real-Time Chat (WhatsApp / Messenger)
- **Transport:** Persistent WebSocket / TCP কানেকশন (`Chat Gateway` সার্ভারে)।
- **Session Mapping:** Redis-এ `user_id -> gateway_server_id`।
- **Delivery:** Sender -> Gateway A -> Kafka/PubSub -> Gateway B -> Receiver (অফলাইন থাকলে Push Notification + Inbox Table)।
- **Group Chat:** ছোট গ্রুপ (<=৫০০) -> Fan-out on write; বড় ব্রডকাস্ট চ্যানেল -> Pull/Pagination।

## ৩. Video Streaming (YouTube / Netflix)
- **Upload:** Chunked Upload -> Object Storage (S3/GCS) -> DAG Transcoding Pipeline (1080p, 720p, 480p HLS/DASH chunks)।
- **Playback:** Adaptive Bitrate Streaming (ABR) + Global CDN PoPs।

## ৪. Ride Sharing (Uber)
- **Location Tracking:** Geohash / Google S2 Geometry দিয়ে ম্যাপকে সেলে ভাগ করে প্রতি ৪ সেকেন্ডে ড্রাইভার লোকেশন আপডেট।

## ৫. News Feed (Twitter/X / Meta)
- **Hybrid Fan-Out:** সাধারণ ইউজারের পোস্ট **Fan-out on Write** (ফলোয়ারদের Redis Timeline-এ পুশ); সেলিব্রিটিদের (১০M+ ফলোয়ার) পোস্ট **Fan-out on Read** করে মার্জ করা!

এই ফোল্ডারে URL Shortener-এর Base62 প্রোটোটাইপ + টেস্ট দেওয়া হয়েছে: `go test -v ./19_SYSTEM_DESIGN/20_System_Design_Case_Studies`
