# MongoDB with Go (`go.mongodb.org/mongo-driver/v2/mongo`)

MongoDB ডকুমেন্ট BSON ফরম্যাটে স্টোর করে। প্রোডাকশনে:
- সবসময় সিঙ্গেল `mongo.Client` পুরো অ্যাপ্লিকেশন জুড়ে শেয়ার করুন (এটি অভ্যন্তরীণভাবে কানেকশন পুল ম্যানেজ করে)।
- প্রতিটি কোয়েরিতে `context.WithTimeout` দিন।
- `bson:"field_name,omitempty"` ট্যাগ দিয়ে BSON ম্যাপিং করুন।
টেস্ট রান: `go test -v ./15_DATABASE_ENGINEERING/18_MongoDB`
