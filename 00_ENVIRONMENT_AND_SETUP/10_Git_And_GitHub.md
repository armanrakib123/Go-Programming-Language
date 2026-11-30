# Git এবং GitHub — Go ইঞ্জিনিয়ারদের জন্য প্রোডাকশন গাইড

FAANG এবং যেকোনো আধুনিক সফটওয়্যার টিমে কোড লেখার চেয়ে গুরুত্বপূর্ণ হলো **সঠিক Version Control ও Code Review workflow** মেনে চলা। যেহেতু Go Modules সরাসরি Git ট্যাগ (`v1.2.3`) এবং Repository URL (`github.com/user/repo`) ব্যবহার করে, তাই Go ও Git-এর সম্পর্ক অত্যন্ত গভীর।

---

## ১. Go প্রজেক্টের জন্য আদর্শ `.gitignore`

কখনোই compiled binaries, IDE settings বা environment secrets Git-এ commit করবেন না।

```gitignore
# Compiled binaries এবং test binaries
*.exe
*.exe~
*.dll
*.so
*.dylib
*.test
*.out

# Coverage রিপোর্ট
coverage.txt
coverage.html

# IDE ও OS ফাইল
.vscode/
.idea/
.DS_Store
Thumbs.db

# Environment ভেরিয়েবল ও Local Workspace
.env
go.work
go.work.sum
```

---

## ২. প্রতিদিনের কাজের Workflow (Feature Branch Model)

```mermaid
flowchart LR
    A["main (Production Ready)"] --> B["git checkout -b feat/rate-limiter"]
    B --> C["কোড লেখা + go test -race ./..."]
    C --> D["git add & git commit"]
    D --> E["git push origin feat/rate-limiter"]
    E --> F["Pull Request (PR) & Code Review"]
    F --> A
```

### অপরিহার্য কমান্ডসমূহ:

```bash
# ১. নতুন রিপোজিটরি শুরু করা
git init
git branch -M main

# ২. সর্বশেষ কোড নিয়ে নতুন ব্রাঞ্চ খোলা
git pull origin main
git checkout -b feat/lru-cache

# ৩. পরিবর্তিত ফাইল দেখা ও commit করা
git status
git diff
git add .
git commit -m "feat(cache): add thread-safe LRU cache with TTL"

# ৪. পুশ করা ও PR তৈরি
git push -u origin feat/lru-cache
```

---

## ৩. Semantic Versioning (`vMAJOR.MINOR.PATCH`) ও Go Modules

Go-তে লাইব্রেরি প্রকাশ করতে Git Tag ব্যবহার করা হয়:

| ভার্সন অংশ | কখন বাড়াবেন | উদাহরণ |
| :--- | :--- | :--- |
| **PATCH** | Bug fix (API অপরিবর্তিত) | `v1.2.0` -> `v1.2.1` |
| **MINOR** | নতুন backward-compatible ফিচার | `v1.2.1` -> `v1.3.0` |
| **MAJOR** | Breaking change (আগের API ভেঙে গেলে) | `v1.3.0` -> `v2.0.0` |

> **FAANG ইন্টারভিউ টিপ (Semantic Import Versioning):**
> Go Modules-এ একটি বিশেষ নিয়ম আছে: যখন কোনো module **v2 বা তার বেশি** (`v2.0.0+`) ভার্সনে যায়, তখন `go.mod`-এ module path-এর শেষে `/v2` যোগ করতে হয় (`github.com/org/repo/v2`)। এর ফলে একই প্রজেক্টে পুরনো `v1` এবং নতুন `v2` একসাথে কোনো conflict ছাড়াই ব্যবহার করা যায়!

```bash
# নতুন রিলিজ ট্যাগ তৈরি ও GitHub-এ পাঠানো
git tag v1.0.0
git push origin v1.0.0
```

---

## ৪. Pre-Push চেকলিস্ট (Code Review-তে পাস করার জন্য)

Push করার আগে সবসময় নিচের কমান্ডগুলো চালান:

```bash
gofmt -s -w .          # কোড ফরম্যাটিং ঠিক করা
go vet ./...           # সম্ভাব্য লজিক বাগ খোঁজা
go test -race ./...    # সব টেস্ট ও ডেটা রেস যাচাই করা
go mod tidy            # অপ্রয়োজনীয় ডিপেন্ডেন্সি পরিষ্কার করা
```

## ৫. সাধারণ ভুল যা এড়িয়ে চলবেন (Pitfalls)
1. **বড় binary ফাইল commit করা:** `git push` ধীর করে দেয় এবং repo ফুলে ওঠে।
2. **Force push on `main` (`git push -f origin main`):** টিমের অন্যদের ইতিহাস নষ্ট করে দেয়; কখনোই শেয়ার্ড ব্রাঞ্চে করবেন না।
3. **Commit message অস্পষ্ট রাখা:** `"fix"` বা `"update"` না লিখে `"fix(http): prevent goroutine leak on request timeout"` লিখুন।
