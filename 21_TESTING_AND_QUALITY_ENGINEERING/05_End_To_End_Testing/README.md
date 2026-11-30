# End-to-End (E2E) Testing (`httptest.NewServer` দিয়ে সম্পূর্ণ HTTP ফ্লো)

E2E টেস্ট পুরো স্ট্যাক (Router -> Middleware -> Service -> Store -> JSON Response) আসল TCP/HTTP কলের মাধ্যমে যাচাই করে।
টেস্ট রান: `go test -v ./21_TESTING_AND_QUALITY_ENGINEERING/05_End_To_End_Testing`
