# Distributed Transactions — 2PC vs Saga vs TCC

1. **Two-Phase Commit (2PC):**
   - Phase 1 (Prepare): Coordinator সব অংশগ্রহণকারীকে জিজ্ঞেস করে "কমিট করতে পারবে?" (তারা lock ধরে রাখে!)
   - Phase 2 (Commit/Abort): সবাই হ্যাঁ বললে commit।
   - **দুর্বলতা:** Blocking প্রোটোকল—Coordinator ক্র্যাশ করলে লক আটকে থাকে; উচ্চ থ্রুপুটে অনুপযুক্ত।
2. **Saga (Eventual Consistency):** লোকাল ACID ট্রানজ্যাকশন + ব্যর্থতায় Compensating action।
3. **TCC (Try-Confirm-Cancel):** পেমেন্ট/ইনভেন্টরি রিজার্ভেশনের জন্য ব্যবহৃত ২-ধাপের বিজনেস-লেভেল রিজার্ভেশন।
