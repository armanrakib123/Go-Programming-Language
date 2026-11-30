# Thread-Safe LLD Design

বাস্তব সিস্টেমে একই সাথে ১০টি গাড়ি Parking Lot-এ ঢুকতে পারে বা ২ জন ইউজার একই সিট বুক করতে পারে!
- **Critical Section ছোট রাখুন:** `sync.Mutex` লকের ভেতর কখনো নেটওয়ার্ক কল বা `time.Sleep` করবেন না।
- **Deadlock এড়াতে Lock Ordering:** একাধিক অ্যাকাউন্ট ট্রান্সফার করলে সবসময় `min(id1, id2)`-এর লক আগে নিন!
