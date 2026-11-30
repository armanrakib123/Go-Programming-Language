//go:build ignore

package main

// ============================================================================
// বিষয়: Named Return Values ও Naked Return
// ============================================================================
// (ক) কী এবং কেন:
// ফাংশন সিগনেচারে রিটার্ন ভ্যারিয়েবলের নাম দিলে তা ডকুমেন্টেশনের মতো কাজ করে
// এবং শুরুতেই zero value দিয়ে ইনিশিয়ালাইজ হয়।
//
// (খ) FAANG ইন্টারভিউ টিপস:
// - Named return কেবল ছোট ফাংশনে অথবা `defer`-এ রিটার্ন এরর/ভ্যালু মডিফাই
//   করার জন্য (`recover` থেকে এরর সেট করতে) ব্যবহার করুন।
// - বড় ফাংশনে naked `return` ব্যবহার করলে কোড পড়া কঠিন হয়—এড়িয়ে চলুন!
//
// (গ) রান করার কমান্ড:
// go run 02_FUNCTIONS_AND_CLOSURES/05_Named_Return.go
// ============================================================================

import "fmt"

func rectangleStats(w, h float64) (area, perimeter float64) {
	area = w * h
	perimeter = 2 * (w + h)
	return // naked return: area এবং perimeter ফেরত যাবে
}

// defer কীভাবে named return value বদলাতে পারে (জনপ্রিয় ইন্টারভিউ প্রশ্ন!)
func doubleAfterReturn(x int) (result int) {
	defer func() {
		result *= 2
	}()
	return x + 1 // প্রথমে result = x+1 হয়, তারপর defer চলে: result *= 2
}

func main() {
	a, p := rectangleStats(5, 3)
	fmt.Printf("ক্ষেত্রফল=%.1f, পরিসীমা=%.1f\n", a, p)
	fmt.Println("doubleAfterReturn(4):", doubleAfterReturn(4)) // (4+1)*2 = 10
}
