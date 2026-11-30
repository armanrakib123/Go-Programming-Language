# Slices Interview Questions (খুবই কমন ট্র্যাপ!)

1. **প্রশ্ন:** Slice-এর ভেতরের গঠন কী?  
   **উত্তর:** 3-word struct: `(Data *T, Len int, Cap int)` = ২৪ বাইট (64-bit OS)।
2. **প্রশ্ন:** একটি ফাংশনে `s` পাস করে `s = append(s, 99)` করলে কলারের স্লাইসে কি `99` দেখা যাবে?  
   **উত্তর:** **না!** Slice header pass-by-value হয়, তাই ফাংশনের ভেতরের নতুন `Len` (এবং রি-অ্যালোকেট হলে নতুন `Data` pointer) কলারের কাছে ফেরে না। এজন্য `append` সবসময় রিটার্ন করে!
3. **প্রশ্ন:** Subslice aliasing কীভাবে ঠেকাবেন?  
   **উত্তর:** Full slice expression `s[low:high:high]` বা `copy()` ব্যবহার করে।
