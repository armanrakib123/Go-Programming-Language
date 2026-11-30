# Saga Pattern — মাইক্রোসার্ভিসে ডিস্ট্রিবিউটেড ট্রানজ্যাকশন

২-Phase Commit (2PC) মাইক্রোসার্ভিসে স্কেল করে না। তাই বড় বিজনেস ফ্লো ছোট ছোট লোকাল ট্রানজ্যাকশনের সিরিজ হিসেবে চালানো হয়:
1. **Forward steps:** `ReserveInventory` -> `ChargePayment` -> `ConfirmOrder`।
2. **Compensating Transactions (Rollback):** যদি `ChargePayment` ফেইল করে, তবে উল্টো দিকে `ReleaseInventory` চালিয়ে স্টেট ঠিক করা!
- **Choreography Saga:** ইভেন্ট দিয়ে (ছোট ফ্লো)।
- **Orchestration Saga:** কেন্দ্রীয় Saga Orchestrator দিয়ে (জটিল ফ্লো—ডিবাগ করা সহজ)।
