# SQL ফান্ডামেন্টালস (`SQL Fundamentals`)

`SQL` (Structured Query Language) হলো রিলেশনাল ডাটাবেজ (`RDBMS`) পরিচালনা ও কুয়েরি করার স্ট্যান্ডার্ড ভাষা। FAANG-লেভেল ব্যাকএন্ড ইঞ্জিনিয়ারিং-এ শুধু `SELECT * FROM users` জানাই যথেষ্ট নয়—কুয়েরির এক্সিকিউশন অর্ডার, `JOIN` অ্যালগরিদম, উইন্ডো ফাংশন (`Window Functions`), `CTE`, এবং `NULL`-এর সূক্ষ্ম আচরণ জানা অত্যন্ত জরুরি।

---

## ১. SQL কুয়েরির লজিক্যাল এক্সিকিউশন অর্ডার (`Logical Execution Order`)

আমরা যে ক্রমে `SQL` লিখি, ডাটাবেজ ইঞ্জিন ঠিক সেই ক্রমে এক্সিকিউট করে না!

```
লেখার ক্রম (Syntax Order):     এক্সিকিউশন ক্রম (Execution Order):
1. SELECT                         1. FROM / JOIN
2. FROM                           2. WHERE
3. WHERE                          3. GROUP BY
4. GROUP BY                       4. HAVING
5. HAVING                         5. WINDOW FUNCTIONS (OVER)
6. ORDER BY                       6. SELECT (Alias তৈরি হয় এখানে)
7. LIMIT / OFFSET                 7. DISTINCT
                                  8. ORDER BY
                                  9. LIMIT / OFFSET
```

> **ইন্টারভিউ টিপ:** এই কারণেই `WHERE` ক্লজে `SELECT`-এ তৈরি করা alias ব্যবহার করা যায় না, কিন্তু `ORDER BY`-তে ব্যবহার করা যায়।

---

## ২. SQL কমান্ডের প্রকারভেদ

| ক্যাটাগরি | পূর্ণরূপ | প্রধান কমান্ড | কাজ |
| :--- | :--- | :--- | :--- |
| `DDL` | Data Definition Language | `CREATE`, `ALTER`, `DROP`, `TRUNCATE` | টেবিল ও স্কিমা গঠন পরিবর্তন |
| `DML` | Data Manipulation Language | `INSERT`, `UPDATE`, `DELETE` | ডেটা যোগ, পরিবর্তন ও মুছা |
| `DQL` | Data Query Language | `SELECT` | ডেটা পড়া |
| `DCL` | Data Control Language | `GRANT`, `REVOKE` | পারমিশন নিয়ন্ত্রণ |
| `TCL` | Transaction Control Language | `BEGIN`, `COMMIT`, `ROLLBACK`, `SAVEPOINT` | ট্রানজ্যাকশন পরিচালনা |

---

## ৩. `JOIN` এবং ভেতরের অ্যালগরিদম

### প্রধান JOIN সমূহ
- `INNER JOIN`: উভয় টেবিলে ম্যাচিং রো রিটার্ন করে।
- `LEFT JOIN` (`LEFT OUTER JOIN`): বাম টেবিলের সব রো + ডান টেবিলের ম্যাচিং রো (না থাকলে `NULL`)।
- `RIGHT JOIN`: ডান টেবিলের সব রো।
- `FULL OUTER JOIN`: দুই টেবিলের সব রো।
- `CROSS JOIN`: কার্তেসিয়ান প্রোডাক্ট ($M \times N$)।
- `SELF JOIN`: একই টেবিলের সাথে নিজের জয়েন (যেমন: employee-manager হায়ারার্কি)।

### ডাটাবেজ ইঞ্জিন কীভাবে `JOIN` চালায়?
1. **Nested Loop Join:** ছোট টেবিল বা ইনডেক্সড লুকআপের জন্য সেরা ($O(N \log M)$)।
2. **Hash Join:** বড় আন-ইনডেক্সড টেবিলের ইকুয়ালিটি জয়েনের (`=`) জন্য সেরা ($O(N + M)$)।
3. **Merge Join (Sort-Merge):** উভয় ইনপুট আগে থেকেই সর্টেড থাকলে বা ইনডেক্সড রেঞ্জে ব্যবহার হয়।

---

## ৪. `CTE` এবং `Window Functions` (FAANG ইন্টারভিউ ফেভারিট)

### Common Table Expression (`CTE`)
পঠনযোগ্যতা বাড়ায় এবং রিকার্সিভ কুয়েরি লিখতে সাহায্য করে:
```sql
WITH high_earners AS (
    SELECT id, name, department_id, salary
    FROM employees
    WHERE salary > 120000
)
SELECT d.name AS department, COUNT(*) AS top_earner_count
FROM high_earners h
JOIN departments d ON d.id = h.department_id
GROUP BY d.name;
```

### Window Functions (`ROW_NUMBER`, `RANK`, `DENSE_RANK`, `LAG`, `LEAD`)
`GROUP BY` রো কমিয়ে দেয়, কিন্তু `Window Function` প্রতিটি রো রেখেই অ্যাগ্রিগেশন করে:
```sql
SELECT
    employee_id,
    department_id,
    salary,
    DENSE_RANK() OVER (PARTITION BY department_id ORDER BY salary DESC) AS dept_rank,
    LAG(salary) OVER (PARTITION BY department_id ORDER BY salary DESC) AS prev_salary
FROM employees;
```
- `ROW_NUMBER()`: ইউনিক ক্রমিক (1, 2, 3, 4)
- `RANK()`: টাই হলে একই র‍্যাংক, পরের নম্বর স্কিপ (1, 2, 2, 4)
- `DENSE_RANK()`: টাই হলে একই র‍্যাংক, নম্বর স্কিপ হয় না (1, 2, 2, 3)

---

## ৫. `NULL`-এর থ্রি-ভ্যালুড লজিক (`3-Valued Logic`)

SQL-এ `NULL` মানে "অজানা মান" (শূন্য বা খালি স্ট্রিং নয়):
- `NULL = NULL` এর ফলাফল `TRUE` নয়, `UNKNOWN`!
- তাই সবসময় `IS NULL` বা `IS NOT NULL` ব্যবহার করতে হয়।
- `NOT IN (1, 2, NULL)` কখনোই কোনো রো রিটার্ন করবে না! কারণ `x != NULL` মানে `UNKNOWN`। এর বদলে `NOT EXISTS` ব্যবহার করা নিরাপদ।

---

## ৬. Go প্রোজেক্টে SQL সেরা চর্চা

- কখনোই `fmt.Sprintf` দিয়ে SQL স্ট্রিং বানাবেন না (`SQL Injection` হয়); সবসময় parameterized placeholder (`$1`, `?`) ব্যবহার করুন।
- `SELECT *` এড়িয়ে চলুন; প্রয়োজনীয় কলাম উল্লেখ করুন যাতে স্কিমা পরিবর্তনে Go স্ট্রাক্ট ভেঙে না যায় এবং `Covering Index` কাজ করতে পারে।
- `QueryContext` ব্যবহার করে সবসময় `context.Context` পাস করুন যাতে ক্লায়েন্ট ডিসকানেক্ট হলে কুয়েরি ক্যানসেল হয়।
