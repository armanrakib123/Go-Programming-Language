# Mutex Interview Questions

1. **প্রশ্ন:** `Mutex` বনাম `RWMutex` কখন ব্যবহার করবেন?  
   **উত্তর:** Read ৯০%+ এবং ক্রিটিক্যাল সেকশন কিছুটা বড় হলে `RWMutex` (একাধিক রিডার একসাথে); নইলে সাধারণ `Mutex` দ্রুত ও সরল।
2. **প্রশ্ন:** Go-এর `sync.Mutex` কি Reentrant?  
   **উত্তর:** **না!** একই goroutine একই Mutex দুইবার Lock করলে সাথে সাথে Deadlock হবে!
3. **প্রশ্ন:** `Mutex` Starvation Mode কী?  
   **উত্তর:** কোনো goroutine ১ms-এর বেশি অপেক্ষা করলে Mutex Normal থেকে Starvation মোডে যায়, যেখানে লক সরাসরি সবচেয়ে দীর্ঘ সময় অপেক্ষমাণ goroutine-এর হাতে দেওয়া হয়।
