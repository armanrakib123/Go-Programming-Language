# Testify (`github.com/stretchr/testify`) — Assert, Require ও Suite

- `assert.Equal(t, want, got)` -> ফেইল হলে টেস্ট চালিয়ে যায়।
- `require.NoError(t, err)` -> ফেইল হলে সাথে সাথে টেস্ট থামায় (পরের nil pointer panic এড়াতে!)।
Google-এ সাধারণত পিওর `testing` + `google/go-cmp` বেশি পছন্দ করা হয়; তবে ইন্ডাস্ট্রিতে `testify` বহুল ব্যবহৃত। এই প্যাকেজে stdlib দিয়ে নিজস্ব `RequireNoError` / `Equal` হেল্পার দেখানো হয়েছে।
টেস্ট রান: `go test -v ./21_TESTING_AND_QUALITY_ENGINEERING/03_Testify`
