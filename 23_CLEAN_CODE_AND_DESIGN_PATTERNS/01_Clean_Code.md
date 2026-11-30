# Clean Code in Go — সরলতা, স্পষ্টতা ও রক্ষণাবেক্ষণযোগ্যতা

1. **Clear is better than clever:** চতুর এক-লাইনারের চেয়ে সহজ-বোধ্য কোড লিখুন।
2. **Shallow Nesting & Early Return:** `if err != nil { return err }` দিয়ে "Happy path"-কে বামদিকে সোজা রাখুন।
3. **Small Focused Functions:** প্রতিটি ফাংশন একটি নির্দিষ্ট কাজ করবে।
4. **Meaningful Names:** ছোট স্কোপে ছোট নাম (`i`, `r`, `w`), বড় স্কোপে বর্ণনামূলক নাম (`userRepo`, `orderService`)।
