# Go Runtime Internals (Bootstrapping, Stack Growth, Netpoller, Sysmon)

Go কোনো VM (JVM)-এ চলে না; কম্পাইলড বাইনারির ভেতরেই নিজের **Runtime** (Scheduler, Garbage Collector, Memory Allocator, Network Poller) এম্বেড করা থাকে!
- **Stack:** ২ KB থেকে শুরু হয়ে প্রয়োজনে দ্বিগুণ হয়।
- **Netpoller:** OS-এর `epoll`/`kqueue`/`IOCP` ব্যবহার করে নন-ব্লকিং নেটওয়ার্ক I/O পরিচালনা করে।
- **Sysmon:** ব্যাকগ্রাউন্ড মনিটর থ্রেড যা দীর্ঘসময় চলা goroutine-কে preempt করে ও idle মেমরি OS-কে ফেরত দেয়।
