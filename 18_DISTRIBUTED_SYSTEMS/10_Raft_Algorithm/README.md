# Raft Consensus Algorithm — Leader Election ও Log Replication

Raft ক্লাস্টারে প্রতিটি নোড ৩টি স্টেটের একটিতে থাকে: **Follower**, **Candidate**, অথবা **Leader**।
1. **Leader Election:** Follower নির্ধারিত `ElectionTimeout` (randomized 150–300ms) এর মধ্যে Heartbeat না পেলে `term++` করে Candidate হয় ও `RequestVote` পাঠায়। সংখ্যাগরিষ্ঠ ভোট (`> N/2`) পেলে Leader হয়!
2. **Log Replication:** Leader ক্লায়েন্টের কমান্ড নিজের লগে Append করে, সব Follower-কে `AppendEntries` পাঠায়, সংখ্যাগরিষ্ঠ ACK পেলে Commit করে।
টেস্ট রান: `go test -v ./18_DISTRIBUTED_SYSTEMS/10_Raft_Algorithm`
