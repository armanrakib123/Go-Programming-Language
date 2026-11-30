# Replication Strategies (Leader-Follower, Multi-Leader, Leaderless)

1. **Single-Leader (Primary-Replica):** সব Write লিডারে, Read রেপ্লিকায় (PostgreSQL, MySQL)।
   - **Sync vs Async:** Sync-এ zero data loss কিন্তু ল্যাটেন্সি বেশি; Async-এ লিডার ক্র্যাশ করলে শেষ কিছু write হারানোর ঝুঁকি থাকে।
2. **Multi-Leader:** একাধিক ডেটাসেন্টারে write; Conflict resolution (LWW / CRDT) লাগে।
3. **Leaderless (Dynamo-style Quorum):** `W + R > N` (যেমন `N=3, W=2, R=2`) মেনে কোয়ারাম পড়া ও লেখা।
