# Property-Based Testing (`testing/quick` ও Invariant যাচাই)

নির্দিষ্ট উদাহরণ দেওয়ার বদলে প্রোগ্রামের গাণিতিক **Invariant** (যেমন `Reverse(Reverse(x)) == x`, বা `Encode -> Decode == Original`) হাজার র‍্যান্ডম ইনপুটে পরীক্ষা করা হয়!
টেস্ট রান: `go test -v ./21_TESTING_AND_QUALITY_ENGINEERING/10_Property_Based_Testing`
