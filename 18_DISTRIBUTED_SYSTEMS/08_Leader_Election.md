# Leader Election — স্প্লিট-ব্রেইন ছাড়াই নেতা নির্বাচন

ক্লাস্টারে একসাথে কেবল **একজন** লিডার নিশ্চিত করতে হয়:
- **Bully / Ring Algorithm:** তাত্ত্বিক।
- **প্রোডাকশনে:** Raft / Paxos (Etcd, Consul, ZooKeeper Leases)।
- **Fencing Token / Term Number:** পুরোনো লিডার নেটওয়ার্ক বিচ্ছিন্নতা থেকে ফিরে এলে নতুন উচ্চতর `term` দেখে সাথে সাথে পদত্যাগ (step down) করে।
