# Test Doubles (Dummy, Stub, Spy, Fake, Mock — Google SWE Book সংজ্ঞা)

1. **Dummy:** শুধু প্যারামিটার পূরণের জন্য (`nil` বা খালি struct)।
2. **Stub:** হার্ডকোডেড উত্তর দেয়।
3. **Spy:** কয়বার ও কী আর্গুমেন্টে কল হয়েছে তা রেকর্ড করে।
4. **Fake (Google-এর সবচেয়ে প্রিয়!):** বাস্তবের মতো কাজ করা হালকা ইমপ্লিমেন্টেশন (যেমন ইন-মেমরি map-ভিত্তিক Repository)!
5. **Mock:** আগে থেকে সেট করা expectation যাচাই করে।
টেস্ট রান: `go test -v ./21_TESTING_AND_QUALITY_ENGINEERING/07_Test_Doubles`
