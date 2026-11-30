# Garbage Collector Internals (Tri-Color Mark-and-Sweep + Write Barrier)

- **Tri-Color:** White (অজানা/সংগ্রহযোগ্য), Grey (চেক বাকি), Black (জীবিত ও চিলড্রেন চেকড)।
- **Write Barrier:** Concurrent marking-এর সময় প্রোগ্রাম কোনো পয়েন্টার বদলালে তা মিস না হয় সেজন্য Write Barrier (Hybrid Yuasa-Dijkstra) সক্রিয় থাকে।
- **GC Pacer:** নতুন অ্যালোকেশন হারের সাথে তাল মিলিয়ে ব্যাকগ্রাউন্ড GC ওয়ার্কার চালায় (~২৫% CPU বাজেট)।
