# Consensus Algorithms — Paxos, Raft ও Zab

**সমস্যা:** একাধিক আনরিলায়েবল মেশিনকে কীভাবে একটি একক মান বা লগ ক্রমে একমত করানো যায় (যদি $(N-1)/2$ সংখ্যক নোড মারা যায় তবুও)?
- **Paxos:** Lamport-এর মূল অ্যালগরিদম (Single-decree ও Multi-Paxos)—খুবই শক্তিশালী কিন্তু বোঝা ও ইমপ্লিমেন্ট করা জটিল।
- **Raft:** Understandability-র জন্য ডিজাইন করা—Leader Election, Log Replication, Safety। Etcd (Kubernetes-এর হৃদপিণ্ড!) এবং CockroachDB-তে ব্যবহৃত।
- **Quorum:** $N = 2f + 1$ নোড থাকলে সর্বোচ্চ $f$ টি ক্র্যাশ সহ্য করা যায়।
