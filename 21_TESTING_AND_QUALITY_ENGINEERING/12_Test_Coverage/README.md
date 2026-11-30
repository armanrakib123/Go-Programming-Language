# Test Coverage (`go test -coverprofile=coverage.out` ও HTML রিপোর্ট)

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```
৮০%+ কভারেজ ভালো লক্ষ্য, তবে ১০০% কভারেজের চেয়ে ক্রিটিক্যাল এজ-কেস (error paths, concurrency, boundary values) টেস্ট করা বেশি জরুরি!
টেস্ট রান: `go test -cover ./21_TESTING_AND_QUALITY_ENGINEERING/12_Test_Coverage`
