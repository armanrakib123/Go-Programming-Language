# Configuration Management (12-Factor App + Fail-Fast Validation)

কনফিগারেশন Env Vars থেকে লোড করে **স্টার্টআপেই** ভ্যালিডেট করুন—ভুল বা অনুপস্থিত ENV থাকলে অ্যাপ সাথে সাথে এরর দিয়ে থামবে, মাঝপথে প্রোডাকশনে ক্র্যাশ করবে না!
টেস্ট রান: `go test -v ./30_PRODUCTION_ENGINEERING/03_Configuration_Management`
