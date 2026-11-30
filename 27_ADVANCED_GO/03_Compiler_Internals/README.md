# Go Compiler Internals (`gc` Pipeline)

Go কম্পাইলার `cmd/compile` ৪টি প্রধান ধাপে চলে:
1. **Parsing & AST:** সোর্স কোড -> Abstract Syntax Tree (`go/ast`)।
2. **Type Checking & Escape Analysis:** টাইপ যাচাই + কোন ভ্যারিয়েবল Stack বনাম Heap-এ যাবে তা নির্ধারণ (`go build -gcflags="-m"`)।
3. **SSA (Static Single Assignment):** মেশিন-স্বাধীন অপ্টিমাইজেশন (Dead code elimination, Bounds check elimination, Inlining)।
4. **Machine Code Generation:** টার্গেট CPU আর্কিটেকচার (amd64, arm64) বাইনারি তৈরি।
