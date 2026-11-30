//go:build ignore

package main

// ============================================================================
// বিষয়: Graceful Shutdown (চলমান কাজ শেষ করে নিরাপদে সার্ভিস বন্ধ করা)
// ============================================================================
// (ক) কী এবং কেন:
// Kubernetes বা প্রোডাকশনে SIGTERM/SIGINT এলে সাথে সাথে প্রসেস মেরে ফেললে
// চলমান HTTP রিকোয়েস্ট বা DB ট্রানজ্যাকশন অর্ধেক অবস্থায় নষ্ট হয়। Graceful Shutdown
// নিশ্চিত করে: (১) নতুন কাজ নেওয়া বন্ধ, (২) চলমান কাজ নির্দিষ্ট deadline-এর মধ্যে শেষ,
// (৩) রিসোর্স (DB, file, channel) ক্লোজ।
//
// (গ) রান করার কমান্ড:
// go run 11_CONCURRENCY_AND_PARALLELISM/26_Graceful_Shutdown.go
// ============================================================================

import (
	"context"
	"fmt"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	// বাস্তব সার্ভারে signal.NotifyContext ব্যবহার করা হয়; ডেমোর জন্য ৩০০ms পরে auto-cancel হবে
	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	appCtx, appCancel := context.WithTimeout(sigCtx, 150*time.Millisecond)
	defer appCancel()

	var inFlight sync.WaitGroup
	inFlight.Add(1)
	go func() {
		defer inFlight.Done()
		fmt.Println("[Worker] চলমান ট্রানজ্যাকশন শুরু হয়েছে...")
		time.Sleep(200 * time.Millisecond) // শাটডাউন শুরু হলেও এটি সম্পূর্ণ হবে!
		fmt.Println("[Worker] চলমান ট্রানজ্যাকশন নিরাপদে কমিট হয়েছে!")
	}()

	<-appCtx.Done()
	fmt.Println("[Main] শাটডাউন সিগন্যাল পাওয়া গেছে; চলমান কাজ শেষ হওয়ার অপেক্ষা...")

	done := make(chan struct{})
	go func() {
		inFlight.Wait()
		close(done)
	}()

	select {
	case <-done:
		fmt.Println("[Main] Graceful Shutdown ১০০% সফল!")
	case <-time.After(1 * time.Second):
		fmt.Println("[Main] Shutdown deadline শেষ, জোরপূর্বক বন্ধ করা হচ্ছে।")
	}
}
