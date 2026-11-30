# Replication in High-Scale Systems

- **Cross-Region Active-Passive:** DR (Disaster Recovery) — RPO (কতটুকু ডেটা হারাতে পারি) ও RTO (কত দ্রুত ফিরব) নির্ধারণ করুন।
- **Cross-Region Active-Active:** লো-ল্যাটেন্সি গ্লোবাল ইউজারদের জন্য (Google Spanner / DynamoDB Global Tables)।
- **Read-Your-Writes Consistency:** ইউজার কিছু আপডেট করলে পরের ৫ সেকেন্ড তাকে Primary-তে রাউট করুন যেন Replication Lag না দেখে।
