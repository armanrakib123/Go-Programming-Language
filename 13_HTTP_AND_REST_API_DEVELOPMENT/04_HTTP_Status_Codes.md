# HTTP Status Codes — সঠিক কোড নির্বাচন

- **2xx (Success):** `200 OK`, `201 Created` (+ `Location` header), `202 Accepted` (async job), `204 No Content` (`DELETE` এর জন্য)।
- **4xx (Client Error):**
  - `400 Bad Request`: ভ্যালিডেশন বা JSON সিনট্যাক্স ভুল
  - `401 Unauthorized`: লগইন/টোকেন নেই বা অবৈধ (Authentication failure)
  - `403 Forbidden`: লগইন আছে কিন্তু পারমিশন নেই (Authorization failure)
  - `404 Not Found`: রিসোর্স নেই
  - `409 Conflict`: ডুপ্লিকেট ইমেইল বা Optimistic Lock কনফ্লিক্ট
  - `429 Too Many Requests`: Rate Limit পার হয়েছে (`Retry-After` দিন)
- **5xx (Server Error):** `500 Internal Server Error`, `502 Bad Gateway`, `503 Service Unavailable`, `504 Gateway Timeout`।
