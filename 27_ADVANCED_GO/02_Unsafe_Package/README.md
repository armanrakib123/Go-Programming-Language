# `unsafe` Package (`unsafe.Sizeof`, `unsafe.Offsetof`, `unsafe.String`)

`unsafe` প্যাকেজ Go-এর টাইপ সেফটি বাইপাস করে।
- `unsafe.String(unsafe.SliceData(b), len(b))` -> শূন্য-কপি `[]byte -> string` (কেবল তখনই নিরাপদ যখন `b` পরে আর বদলাবে না!)।
- **Rust-এর সাথে মিল:** Rust-এও `unsafe { ... }` ব্লক থাকে যেখানে কম্পাইলার মেমরি নিরাপত্তা ডেভেলপারের হাতে ছেড়ে দেয়!
টেস্ট রান: `go test -v ./27_ADVANCED_GO/02_Unsafe_Package`
