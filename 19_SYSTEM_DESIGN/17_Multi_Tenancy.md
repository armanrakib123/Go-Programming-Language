# Multi-Tenancy Architecture (B2B SaaS সিস্টেম ডিজাইন)

৩টি প্রধান মডেল:
1. **Pooled (Shared DB + `tenant_id` column):** সবচেয়ে সাশ্রয়ী; Postgres **Row-Level Security (RLS)** দিয়ে আইসোলেশন নিশ্চিত করতে হয়।
2. **Bridge (Shared Server + Separate Schema per Tenant):** মাঝারি আইসোলেশন ও কাস্টমাইজেশন।
3. **Silo (Separate DB per Enterprise Tenant):** সর্বোচ্চ নিরাপত্তা ও Noisy Neighbor সুরক্ষা (বড় ব্যাংক/হেলথকেয়ার ক্লায়েন্টের জন্য)।
