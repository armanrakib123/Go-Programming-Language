# ACID প্রোপার্টিজ (`ACID Properties`)

ডাটাবেজ ট্রানজ্যাকশন নির্ভরযোগ্য ও ত্রুটিমুক্ত রাখতে **ACID** হলো ৪টি মৌলিক গ্যারান্টি। পেমেন্ট সিস্টেম, ব্যাংকিং, ইনভেন্টরি এবং যেকোনো ক্রিটিক্যাল FAANG সিস্টেমে ACID অপরিহার্য।

```mermaid
flowchart LR
    T["Transaction (Debit + Credit)"] --> A["Atomicity: All or Nothing"]
    T --> C["Consistency: Valid State -> Valid State"]
    T --> I["Isolation: Concurrent Tx Don't Interfere"]
    T --> D["Durability: Committed Data Survives Crash"]
```

---

## ১. Atomicity ("সব হবে, নাহলে কিছুই হবে না")

একটি ট্রানজ্যাকশনের ভেতর একাধিক অপারেশন থাকলে হয় সবগুলো সফলভাবে `COMMIT` হবে, অথবা কোনো একটি ব্যর্থ হলে সবগুলো `ROLLBACK` হয়ে পূর্বের অবস্থায় ফিরে যাবে।

- **উদাহরণ:** Account A থেকে ৳১০০০ কেটে Account B-তে যোগ করা। টাকা কাটার পর সার্ভার ক্র্যাশ করলে বা B-তে যোগ করতে ব্যর্থ হলে A-এর ৳১০০০ ফেরত আসবে।
- **কীভাবে অর্জন করা হয়?** **Undo Log / Write-Ahead Logging (WAL)** ব্যবহার করে। পরিবর্তনের আগের অবস্থা (`before-image`) লগে সংরক্ষিত থাকে।

---

## ২. Consistency ("বৈধ অবস্থা থেকে বৈধ অবস্থায়")

ট্রানজ্যাকশন শুরু হওয়ার আগে ডাটাবেজ যেমন সব কনস্ট্রেইন্ট মেনে চলেছিল, ট্রানজ্যাকশন শেষেও সব `PRIMARY KEY`, `FOREIGN KEY`, `UNIQUE`, `CHECK` কনস্ট্রেইন্ট এবং অ্যাপ্লিকেশন ইনভ্যারিয়েন্ট অক্ষুণ্ণ থাকবে।

- **উদাহরণ:** `CHECK (balance >= 0)` থাকলে কোনো ট্রানজ্যাকশন ব্যালেন্স নেগেটিভ করতে পারবে না; করতে গেলে পুরো ট্রানজ্যাকশন রিজেক্ট হবে।
- **গুরুত্বপূর্ণ পার্থক্য:** CAP থিওরেমের `C` (Linearizability/Data freshness) আর ACID-এর `C` (Invariants/Constraints) এক জিনিস নয়!

---

## ৩. Isolation ("সমান্তরাল ট্রানজ্যাকশন একে অপরকে বাধা দেবে না")

একই সময়ে হাজারো ট্রানজ্যাকশন চললেও প্রতিটি ট্রানজ্যাকশন অনুভব করবে যেন সে একা চলছে—কোনো Dirty Read বা Lost Update হবে না।

- **কীভাবে অর্জন করা হয়?**
  - **Locking (`2PL` - Two-Phase Locking):** Row/Gap লক ব্যবহার করে।
  - **MVCC (Multi-Version Concurrency Control):** PostgreSQL ও MySQL InnoDB-তে প্রতিটি ট্রানজ্যাকশন ডেটার একটি কনসিস্টেন্ট স্ন্যাপশট দেখে; রিডার রাইটারকে ব্লক করে না!

---

## ৪. Durability ("একবার COMMIT মানে স্থায়ী")

ট্রানজ্যাকশন `COMMIT` সফল হওয়ার পর মুহূর্তেই বিদ্যুৎ চলে গেলেও বা OS ক্র্যাশ করলেও ডেটা হারাবে না।

- **কীভাবে অর্জন করা হয়?**
  - **Write-Ahead Log (`WAL` / Redo Log):** ডেটা পেজ ডিস্কে ফ্লাশ করার আগেই পরিবর্তনগুলো সিকোয়েনশিয়ালি WAL ফাইলে `fsync()` করে লেখা হয়।
  - ক্র্যাশের পর ডাটাবেজ স্টার্ট হলে WAL রিপ্লে (`crash recovery`) করে কমিটেড ডেটা পুনরুদ্ধার করে।

---

## ৫. Go-তে ACID-নিরাপদ ট্রানজ্যাকশন প্যাটার্ন

```go
func TransferMoney(ctx context.Context, db *sql.DB, fromID, toID int64, amount int64) error {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	// Commit না হলে নিশ্চিতভাবে Rollback হবে (panic বা early return হলেও)
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		"UPDATE accounts SET balance = balance - $1 WHERE id = $2 AND balance >= $1",
		amount, fromID,
	)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return errors.New("insufficient funds or account missing")
	}

	if _, err := tx.ExecContext(ctx,
		"UPDATE accounts SET balance = balance + $1 WHERE id = $2",
		amount, toID,
	); err != nil {
		return err
	}

	return tx.Commit()
}
```

## ৬. FAANG ইন্টারভিউ প্রশ্ন

1. **প্রশ্ন:** `fsync` বন্ধ করলে পারফরম্যান্স বাড়ে কিন্তু ACID-এর কোন প্রোপার্টি নষ্ট হয়?
   - **উত্তর:** `Durability`। OS পেজ ক্যাশে ডেটা থেকে যায়, পাওয়ার ফেইলিউরে কমিটেড ডেটা হারিয়ে যেতে পারে।
2. **প্রশ্ন:** `defer tx.Rollback()` কল করার পর `tx.Commit()` সফল হলে কি এরর হয়?
   - **উত্তর:** Go-এর `database/sql`-এ `Commit()` হয়ে গেলে পরের `Rollback()` শুধু `sql.ErrTxDone` রিটার্ন করে এবং কোনো ক্ষতি করে না। তাই `defer tx.Rollback()` লেখা সেরা অভ্যাস।
