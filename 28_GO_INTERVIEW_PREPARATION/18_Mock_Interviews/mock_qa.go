package gomock

import "sync"

// AlternatingOddEven দুটি goroutine দিয়ে ১ থেকে n পর্যন্ত সঠিক ক্রমে সংগ্রহ করে।
func AlternatingOddEven(n int) []int {
	oddCh := make(chan struct{})
	evenCh := make(chan struct{})
	var res []int
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 1; i <= n; i += 2 {
			<-oddCh
			res = append(res, i)
			if i+1 <= n {
				evenCh <- struct{}{}
			}
		}
	}()

	go func() {
		defer wg.Done()
		for i := 2; i <= n; i += 2 {
			<-evenCh
			res = append(res, i)
			if i+1 <= n {
				oddCh <- struct{}{}
			}
		}
	}()

	if n >= 1 {
		oddCh <- struct{}{}
	}
	wg.Wait()
	return res
}
