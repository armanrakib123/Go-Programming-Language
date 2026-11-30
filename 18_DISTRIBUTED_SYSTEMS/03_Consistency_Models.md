# Consistency Models — শক্তিশালী থেকে দুর্বল ক্রম

1. **Linearizability (Strongest):** একটি write শেষ হওয়ার সাথে সাথেই বিশ্বের সব রিডার নতুন মান দেখবে (যেমন Raft/Paxos quorum read)।
2. **Sequential Consistency:** সব প্রসেস অপারেশনের একই গ্লোবাল অর্ডার দেখবে (কিন্তু রিয়েল-টাইম ঘড়ির সাথে নাও মিলতে পারে)।
3. **Causal Consistency:** কারণ-ও-ফলাফল সম্পর্কিত ইভেন্ট সঠিক ক্রমে দেখা যাবে।
4. **Read-Your-Writes / Monotonic Reads:** ইউজার নিজের পোস্ট করা কমেন্ট সাথে সাথে দেখতে পাবে (Pinned to leader/session)।
5. **Eventual Consistency:** নতুন write বন্ধ হলে অবশেষে সব রেপ্লিকা একই মানে পৌঁছাবে।
