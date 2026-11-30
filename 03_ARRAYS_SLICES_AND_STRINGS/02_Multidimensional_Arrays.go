//go:build ignore

package main

// ============================================================================
// বিষয়: Multidimensional Arrays (ম্যাট্রিক্স ও গ্রিড রিপ্রেজেন্টেশন)
// ============================================================================
// (ক) কী এবং কেন:
// 2D গ্রিড, ডাইনামিক প্রোগ্রামিং টেবিল বা ইমেজ পিক্সেল রাখতে `[rows][cols]T` বা
// `[][]T` ব্যবহার করা হয়। Fixed 2D array মেমরিতে একটানা (contiguous) থাকে—cache-friendly!
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/02_Multidimensional_Arrays.go
// ============================================================================

import "fmt"

func main() {
	matrix := [3][3]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

	diagSum := 0
	for i := 0; i < len(matrix); i++ {
		diagSum += matrix[i][i]
		fmt.Println(matrix[i])
	}
	fmt.Println("প্রধান কর্ণের যোগফল:", diagSum)
}
