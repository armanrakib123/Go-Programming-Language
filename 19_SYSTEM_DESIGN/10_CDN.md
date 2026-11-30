# CDN (Content Delivery Network) — Edge Caching

- ইউজারের ভৌগোলিকভাবে নিকটতম **Edge PoP (Point of Presence)** থেকে Static assets (JS/CSS/Images/Video segments) ও cacheable API রেসপন্স পরিবেশন করে (Latency 200ms -> 15ms!)।
- **Push CDN:** ডেভেলপার আগে থেকেই ফাইল আপলোড করে রাখে।
- **Pull CDN (Cloudflare/CloudFront):** প্রথম রিকোয়েস্টে Origin থেকে টেনে Edge-এ `Cache-Control: max-age=3600` সহ রেখে দেয়।
- **Invalidation:** Content-hashed filenames (`app.9f8a1b.js`) ব্যবহার করলে ক্যাশ purge করার ঝামেলাই থাকে না!
