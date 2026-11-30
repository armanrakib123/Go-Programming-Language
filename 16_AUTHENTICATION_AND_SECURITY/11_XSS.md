# XSS (Cross-Site Scripting) প্রতিরোধ — Go ওয়েব অ্যাপ্লিকেশন

1. **কখনো `template.HTML(userInput)` ব্যবহার করবেন না:** Go-এর `html/template` (নয় `text/template`!) স্বয়ংক্রিয়ভাবে context-aware HTML escaping করে।
2. **HttpOnly Cookies:** Session cookie-তে `HttpOnly: true` রাখলে `document.cookie` দিয়ে চুরি অসম্ভব হয়।
3. **Content-Security-Policy (CSP):** `Content-Security-Policy: default-src 'self'; script-src 'self'` হেডার সেট করুন।
4. JSON API-তে সবসময় `Content-Type: application/json` এবং `X-Content-Type-Options: nosniff` পাঠান।
