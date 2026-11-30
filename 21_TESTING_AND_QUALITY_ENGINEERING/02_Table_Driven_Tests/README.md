# Table-Driven Tests + `t.Run()` Subtests (Go-এর গোল্ড স্ট্যান্ডার্ড)

একই লজিকের জন্য আলাদা ১০টি টেস্ট ফাংশন না লিখে `tests := []struct{ name string; ... }` ও `t.Run(tc.name, ...)` ব্যবহার করুন।
টেস্ট রান: `go test -v ./21_TESTING_AND_QUALITY_ENGINEERING/02_Table_Driven_Tests`
