# REST Architecture — স্কেলেবল API ডিজাইন গাইড

1. **Resource-Oriented URLs:** ক্রিয়া (verb) নয়, বিশেষ্য (noun) ব্যবহার করুন:
   - ভালো: `GET /v1/users/42/orders`
   - খারাপ: `GET /v1/getUserOrders?id=42`
2. **Stateless:** সার্ভার কোনো ইন-মেমরি সেশন না রেখে JWT/Token বা Redis দিয়ে প্রতি রিকোয়েস্ট আলাদাভাবে ভ্যালিডেট করবে, যাতে যেকোনো Pod-এ Load Balance করা যায়।
3. **Consistent Error Envelope:**
   ```json
   {
     "error": {
       "code": "INVALID_INPUT",
       "message": "ইমেইল ফরম্যাট সঠিক নয়",
       "request_id": "req_9a8b7c"
     }
   }
   ```
