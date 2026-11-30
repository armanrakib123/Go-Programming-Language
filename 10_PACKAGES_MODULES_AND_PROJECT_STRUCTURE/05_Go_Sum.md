# `go.sum` ও Cryptographic Checksum Verification

`go.sum` কোনো lockfile (`package-lock.json` বা `Cargo.lock`) নয়—বরং এটি প্রতিটি মডিউল ভার্সন এবং তার `go.mod`-এর **SHA-256 ক্রিপ্টোগ্রাফিক হ্যাশ** সংরক্ষণ করে।

---

## কেন `go.sum` গুরুত্বপূর্ণ?
1. **Supply-Chain Security:** যদি কোনো হ্যাকার বা কম্প্রোমাইজড মিরর একই ভার্সন ট্যাগে (`v1.2.3`) পরিবর্তিত কোড দেয়, `go` সাথে সাথে checksum mismatch দেখিয়ে বিল্ড থামিয়ে দেবে!
2. **Minimal Version Selection (MVS):** Go ডিপেন্ডেন্সি রেজোলিউশনের জন্য MVS অ্যালগরিদম ব্যবহার করে, তাই `go.mod` নিজেই deterministic build নিশ্চিত করে (সবসময় সর্বনিম্ন বৈধ ভার্সন নেয়, যা নতুন মেজর/মাইনর আপগ্রেডে হঠাৎ ভেঙে যাওয়া কমায়)।
3. **Git-এ কমিট করুন:** `go.mod` ও `go.sum` দুটোই সবসময় Git-এ কমিট করতে হবে।
4. অপ্রয়োজনীয় ডিপেন্ডেন্সি সরাতে এবং missing entry ঠিক করতে চালান: `go mod tidy`।
