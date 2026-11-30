# Go Backend Frameworks — তুলনামূলক বিশ্লেষণ (কোনটি কখন বাছবেন?)

| ফ্রেমওয়ার্ক | ভিত্তি | স্ট্যান্ডার্ড `net/http` কম্প্যাটিবল? | সেরা ব্যবহার |
| :--- | :--- | :--- | :--- |
| **Standard Library** | `net/http` (Go 1.22+) | হ্যাঁ (১০০%) | মাইক্রোসার্ভিস, FAANG ইন্টারনাল সার্ভিস |
| **Chi** | `net/http` | হ্যাঁ (১০০%) | মাঝারি/বড় REST API যেখানে Middleware কম্পোজিশন লাগে |
| **Gin** | `httprouter` | আংশিক (`gin.Context`) | দ্রুত CRUD ডেভেলপমেন্ট ও বিশাল কমিউনিটি |
| **Echo** | `net/http` + কাস্টম | আংশিক (`echo.Context`) | ক্লিন error-returning হ্যান্ডলার |
| **Fiber** | `fasthttp` | **না** | আল্ট্রা-হাই HTTP/1.1 থ্রুপুট, Express-ধাঁচের টিম |
| **Gorilla Mux** | `net/http` | হ্যাঁ | লেগ্যাসি প্রজেক্ট ও জটিল regex রাউটিং |
