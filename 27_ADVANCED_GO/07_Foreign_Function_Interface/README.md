# Foreign Function Interface (FFI) — `purego` & C-ABI

CGO ছাড়াও আধুনিক Go প্রজেক্টে `ebitengine/purego` দিয়ে ডাইনামিক শেয়ার্ড লাইব্রেরি (`.so` / `.dll` / `.dylib`) লোড করা যায়, অথবা **Rust** দিয়ে লেখা পারফরম্যান্স-ক্রিটিক্যাল লাইব্রেরিকে `#[no_mangle] pub extern "C"` হিসেবে এক্সপোর্ট করে Go থেকে কল করা যায়!
টেস্ট রান: `go test -v ./27_ADVANCED_GO/07_Foreign_Function_Interface`
