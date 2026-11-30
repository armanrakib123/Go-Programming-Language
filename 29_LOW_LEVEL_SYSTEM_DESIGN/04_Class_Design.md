# Struct / Class Design Guidelines

- প্রতিটি Struct-কে তার নিজস্ব State-এর দায়িত্ব দিন (Invariant রক্ষা করা)।
- Optional ফিল্ডের চেয়ে পরিষ্কার Zero-Value বা Constructor + Options Pattern ব্যবহার করুন।
- Circular dependency এড়াতে ডোমেইন প্যাকেজ আলাদা রাখুন।
