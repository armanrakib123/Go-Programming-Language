# SQL Injection প্রতিরোধ — Parameterized Queries

**ভুল (কখনোই করবেন না):**
```go
query := fmt.Sprintf("SELECT * FROM users WHERE email = '%s'", email) // 💀 বিপজ্জনক!
```

**সঠিক (Parameterized / Prepared Statement):**
```go
row := db.QueryRowContext(ctx, "SELECT id, name FROM users WHERE email = $1", email)
```
ডাইনামিক `ORDER BY` বা কলাম নামের জন্য সবসময় **Strict Allowlist Map** ব্যবহার করুন (কারণ SQL placeholders কলাম বা টেবিল নামে কাজ করে না)।
