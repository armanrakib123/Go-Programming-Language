# Reliability ও Fault Tolerance

**Availability** মানে সিস্টেম এখন উত্তর দিচ্ছে; **Reliability** মানে সিস্টেম দীর্ঘদিন ধরে **সঠিক** উত্তর দিচ্ছে (ডেটা করাপশন বা সাইলেন্ট ফেইলিউর ছাড়া)।
- Checksums (CRC32) দিয়ে ডিস্ক/নেটওয়ার্ক করাপশন ধরা।
- Redundant storage + WAL (Write-Ahead Log)।
- Chaos Engineering (ইনজেক্টেড ফেইলিউর টেস্ট)।
