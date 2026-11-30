# OpenAPI / Swagger ডকুমেন্টেশন (Contract-First API ডিজাইন)

OpenAPI 3.1 স্পেসিফিকেশন দিয়ে API-এর ইনপুট, আউটপুট এবং এরর ফরম্যাট মেশিন-রিডেবল YAML/JSON-এ লেখা হয়।

```yaml
openapi: 3.1.0
info:
  title: FAANG Order Service API
  version: 1.0.0
paths:
  /v1/orders/{id}:
    get:
      summary: অর্ডার বিস্তারিত দেখুন
      parameters:
        - name: id
          in: path
          required: true
          schema:
            type: string
      responses:
        "200":
          description: সফল রেসপন্স
```

**Go ইকোসিস্টেম টুলস:**
- `oapi-codegen`: OpenAPI YAML থেকে স্বয়ংক্রিয়ভাবে Go Server interface ও Client কোড তৈরি করে।
- `swaggo/swag`: কোডের comment annotation থেকে Swagger UI জেনারেট করে।
