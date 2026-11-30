# Generics Interview Questions

1. **প্রশ্ন:** `any` বনাম `comparable`?  
   **উত্তর:** `any` (`interface{}`) যেকোনো টাইপ নেয় কিন্তু `==` করা যায় না; `comparable` কেবল যেসব টাইপে `==`/`!=` বৈধ সেগুলো নেয়।
2. **প্রশ্ন:** `~int` মানে কী?  
   **উত্তর:** `int` এবং যার underlying টাইপ `int` (যেমন `type UserID int`)—সবাই ম্যাচ করবে।
3. **প্রশ্ন:** Go কি Generics-এ পুরো Monomorphization (C++/Rust-এর মতো) করে?  
   **উত্তর:** Go **GC Shape Stenciling + Dictionary Passing** ব্যবহার করে, যাতে বাইনারি সাইজ ও কম্পাইল টাইম বিস্ফোরিত না হয়!
