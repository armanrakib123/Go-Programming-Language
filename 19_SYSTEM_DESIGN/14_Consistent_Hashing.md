# Consistent Hashing in System Design

যখন $N$ টি ক্যাশ সার্ভার আছে, তখন সাধারণ `hash(key) % N` ব্যবহার করলে ১টি সার্ভার যোগ বা বাদ গেলে প্রায় **৯০%+ key মিস** হয়!
**Consistent Hashing Ring:**
- $0$ থেকে $2^{32}-1$ বৃত্তাকার রিংয়ে প্রতিটি সার্ভারকে **১০০–২০০টি Virtual Nodes (vnodes)** হিসেবে বসানো হয় (Uniform distribution + Hot-node প্রতিরোধ)।
- কোনো নোড যোগ/বিয়োগ হলে কেবল তার প্রতিবেশী নোডের $1/N$ ডেটা সরে যায়!
- **ব্যবহার:** Amazon Dynamo, Cassandra, Memcached, Akamai CDN।
