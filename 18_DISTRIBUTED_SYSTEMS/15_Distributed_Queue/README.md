# Distributed Queue — Visibility Timeout & Ack/Requeue

প্রোডাকশন জব কিউ (যেমন AWS SQS) মেসেজ ডেলিভারির পর একটি **Visibility Timeout** সেট করে: কর্মী নির্দিষ্ট সময়ের মধ্যে `Ack()` না করলে মেসেজটি স্বয়ংক্রিয়ভাবে অন্য কর্মীর জন্য আবার দৃশ্যমান হয়!
টেস্ট রান: `go test -v ./18_DISTRIBUTED_SYSTEMS/15_Distributed_Queue`
