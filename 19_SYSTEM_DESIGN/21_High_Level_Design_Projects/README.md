# High-Level Design (HLD) Projects — Google Search Autocomplete & Distributed Rate Limiter

এই ফোল্ডারে Distributed Rate Limiter-এর Sliding Window Counter প্রোটোটাইপ এবং Trie-ভিত্তিক Search Autocomplete HLD আলোচনা করা হয়েছে।
- **Autocomplete (Typeahead):** Prefix Trie-এর প্রতিটি নোডে সরাসরি Top-5 জনপ্রিয় সার্চ কোয়েরি সংরক্ষণ করলে $O(L)$ সময়ে তাৎক্ষণিক উত্তর দেওয়া যায়; ব্যাকগ্রাউন্ডে MapReduce/Flink দিয়ে টপ ফ্রিকোয়েন্সি আপডেট হয়।
টেস্ট রান: `go test -v ./19_SYSTEM_DESIGN/21_High_Level_Design_Projects`
