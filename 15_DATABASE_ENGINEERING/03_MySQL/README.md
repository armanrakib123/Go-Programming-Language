# MySQL ও InnoDB ইঞ্জিনিয়ারিং (`go-sql-driver/mysql`)

**MySQL** (বিশেষত এর ডিফল্ট স্টোরেজ ইঞ্জিন **InnoDB**) হলো বিশ্বের অন্যতম জনপ্রিয় ওপেন-সোর্স RDBMS। Uber, Meta, Shopify এবং Airbnb-এর মতো কোম্পানিগুলো প্রচুর স্কেলে MySQL ব্যবহার করে (যেমন Meta-এর TAO ও Vitess শার্টিং)।

---

## ১. InnoDB-এর মূল আর্কিটেকচার

- **Clustered Primary Key:** InnoDB-তে টেবিলের আসল রো-গুলোই `PRIMARY KEY`-এর B+ Tree লিফ নোডে সংরক্ষিত থাকে! তাই:
  - সবসময় ছোট ও মনোটোনিক্যালি বাড়তে থাকা (যেমন `BIGINT AUTO_INCREMENT` বা `UUIDv7`) `PRIMARY KEY` ব্যবহার করুন।
  - কোনো Secondary Index-এ মূল রো খুঁজে পেতে প্রথমে Secondary B+ Tree থেকে PK নেয়, তারপর Clustered B+ Tree-তে আরেকবার খোঁজে (**Double Lookup**)—যদি না সেটি `Covering Index` হয়!
- **Thread-based Architecture:** প্রতিটি কানেকশনে একটি থ্রেড।
- **Buffer Pool (`innodb_buffer_pool_size`):** ডেটা ও ইনডেক্স পেজ RAM-এ ক্যাশ করে (ডেডিকেটেড সার্ভারে সাধারণত RAM-এর ৭০–৮০%)।
- **Redo Log & Undo Log:** Redo Log ডুরাবিলিটি নিশ্চিত করে; Undo Log রোলব্যাক ও MVCC রিড স্ন্যাপশট দেয়।

---

## ২. Go-তে `go-sql-driver/mysql` প্রোডাকশন DSN ও সেটআপ

MySQL DSN-এ **`parseTime=true`** এবং **`loc=UTC`** না দিলে `DATETIME`/`TIMESTAMP` স্ক্যান করতে এরর বা টাইমজোন বাগ হয়!

```go
package storage

import (
	"database/sql"
	"time"
	// _ "github.com/go-sql-driver/mysql"
)

func OpenMySQL(dsn string) (*sql.DB, error) {
	// উদাহরণ প্রোডাকশন DSN:
	// user:pass@tcp(127.0.0.1:3306)/app_db?parseTime=true&loc=UTC&charset=utf8mb4&collation=utf8mb4_unicode_ci&timeout=5s&readTimeout=10s&writeTimeout=10s
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(30)
	db.SetMaxIdleConns(30)
	// MySQL wait_timeout-এর চেয়ে ছোট রাখুন যাতে সার্ভার কানেকশন কেটে দেওয়ার আগে Go রিসাইকেল করে
	db.SetConnMaxLifetime(5 * time.Minute)
	return db, nil
}
```

---

## ৩. MySQL-এ গুরুত্বপূর্ণ গটচা (`Gotchas`)

1. **`utf8` বনাম `utf8mb4`:** MySQL-এর `utf8` আসলে মাত্র ৩-বাইট (`utf8mb3`), যা ইমোজি (`🚀`) সাপোর্ট করে না! সবসময় `utf8mb4` ব্যবহার করুন।
2. **`sql_mode=STRICT_TRANS_TABLES`:** স্ট্রিক্ট মোড অন না থাকলে বড় স্ট্রিং সাইলেন্টলি ট্রাঙ্কেট হয়ে যায়!
3. **Gap Locks ও Deadlock:** `REPEATABLE READ`-এ InnoDB রেঞ্জ লকিংয়ের জন্য Gap Lock দেয়। হাই-কনকারেন্সি ওয়ার্কলোডে `READ COMMITTED` বিবেচনা করুন যদি Gap Lock কনটেনশন হয়।
4. **Placeholder স্টাইল:** PostgreSQL `$1, $2` নেয়, কিন্তু MySQL নেয় `?`।

---

## ৪. অফলাইন Pure-Go প্যাকেজ রান

এই ফোল্ডারে `mysql_store.go`-তে MySQL-স্টাইল `BatchInsert` (`INSERT INTO ... VALUES (...), (...)`) ও `ON DUPLICATE KEY UPDATE` সিমুলেশন + DSN বিল্ডার ও টেস্ট রয়েছে:
```bash
go test -v ./15_DATABASE_ENGINEERING/03_MySQL/...
```
