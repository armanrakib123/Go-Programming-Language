// Package sorting এ Merge Sort, Randomized Quick Sort, Heap Sort, Counting Sort,
// Quickselect এবং Inversion Count ইমপ্লিমেন্ট করা হয়েছে।
//
// রান করার কমান্ড: go test -v ./20_DATA_STRUCTURES_AND_ALGORITHMS/08_Sorting
package sorting

import "math/rand"

// MergeSort — O(n log n) Time, O(n) Space (Stable Sort)
func MergeSort(nums []int) []int {
	if len(nums) <= 1 {
		res := make([]int, len(nums))
		copy(res, nums)
		return res
	}
	mid := len(nums) / 2
	left := MergeSort(nums[:mid])
	right := MergeSort(nums[mid:])
	return merge(left, right)
}

func merge(left, right []int) []int {
	res := make([]int, 0, len(left)+len(right))
	i, j := 0, 0
	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			res = append(res, left[i])
			i++
		} else {
			res = append(res, right[j])
			j++
		}
	}
	res = append(res, left[i:]...)
	res = append(res, right[j:]...)
	return res
}

// QuickSort — O(n log n) Average Time, O(n^2) Worst, O(log n) Stack Space (In-place)
func QuickSort(nums []int) {
	if len(nums) <= 1 {
		return
	}
	quickSort(nums, 0, len(nums)-1)
}

func quickSort(nums []int, low, high int) {
	if low >= high {
		return
	}
	p := randomizedPartition(nums, low, high)
	quickSort(nums, low, p-1)
	quickSort(nums, p+1, high)
}

func randomizedPartition(nums []int, low, high int) int {
	// Randomized pivot নিলে sorted/reverse-sorted অ্যারেতেও O(n^2) এড়ানো যায়
	pivotIdx := low + rand.Intn(high-low+1)
	nums[pivotIdx], nums[high] = nums[high], nums[pivotIdx]
	pivot := nums[high]
	i := low
	for j := low; j < high; j++ {
		if nums[j] <= pivot {
			nums[i], nums[j] = nums[j], nums[i]
			i++
		}
	}
	nums[i], nums[high] = nums[high], nums[i]
	return i
}

// HeapSort — O(n log n) Time, O(1) Space (In-place)
func HeapSort(nums []int) {
	n := len(nums)
	// Max-heap তৈরি (O(n))
	for i := n/2 - 1; i >= 0; i-- {
		siftDown(nums, i, n)
	}
	// একে একে রুট (সর্বোচ্চ মান) শেষে পাঠিয়ে heap সাইজ কমানো
	for end := n - 1; end > 0; end-- {
		nums[0], nums[end] = nums[end], nums[0]
		siftDown(nums, 0, end)
	}
}

func siftDown(nums []int, root, size int) {
	for {
		left := 2*root + 1
		if left >= size {
			break
		}
		largest := left
		right := left + 1
		if right < size && nums[right] > nums[left] {
			largest = right
		}
		if nums[root] >= nums[largest] {
			break
		}
		nums[root], nums[largest] = nums[largest], nums[root]
		root = largest
	}
}

// CountingSort — O(n + k) Time, O(n + k) Space (Stable, নেগেটিভ সংখ্যাও সাপোর্ট করে)
func CountingSort(nums []int) []int {
	if len(nums) == 0 {
		return nil
	}
	minVal, maxVal := nums[0], nums[0]
	for _, v := range nums {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}

	k := maxVal - minVal + 1
	count := make([]int, k)
	for _, v := range nums {
		count[v-minVal]++
	}
	for i := 1; i < k; i++ {
		count[i] += count[i-1]
	}

	out := make([]int, len(nums))
	// স্থিতিশীল (stable) রাখার জন্য ডান থেকে বামে প্লেস করি
	for i := len(nums) - 1; i >= 0; i-- {
		idx := nums[i] - minVal
		count[idx]--
		out[count[idx]] = nums[i]
	}
	return out
}

// KthLargest (Quickselect) — O(n) Average Time, O(1) Extra Space
// ইনপুট স্লাইসের কপি নিয়ে কাজ করে যাতে অরিজিনাল স্লাইস নষ্ট না হয়।
func KthLargest(nums []int, k int) (int, bool) {
	if k < 1 || k > len(nums) {
		return 0, false
	}
	arr := make([]int, len(nums))
	copy(arr, nums)
	targetIdx := len(arr) - k

	l, r := 0, len(arr)-1
	for l <= r {
		p := randomizedPartition(arr, l, r)
		if p == targetIdx {
			return arr[p], true
		}
		if p < targetIdx {
			l = p + 1
		} else {
			r = p - 1
		}
	}
	return 0, false
}

// CountInversions — O(n log n) Time, O(n) Space
// Merge Sort ব্যবহার করে কতগুলো জোড়া (i < j এবং nums[i] > nums[j]) আছে তা গণনা করে।
func CountInversions(nums []int) int {
	if len(nums) <= 1 {
		return 0
	}
	arr := make([]int, len(nums))
	copy(arr, nums)
	tmp := make([]int, len(nums))
	return mergeCount(arr, tmp, 0, len(arr)-1)
}

func mergeCount(arr, tmp []int, l, r int) int {
	if l >= r {
		return 0
	}
	mid := l + (r-l)/2
	inv := mergeCount(arr, tmp, l, mid) + mergeCount(arr, tmp, mid+1, r)

	i, j, k := l, mid+1, l
	for i <= mid && j <= r {
		if arr[i] <= arr[j] {
			tmp[k] = arr[i]
			i++
		} else {
			// arr[i] > arr[j] হলে, বাম অংশের i থেকে mid পর্যন্ত সব এলিমেন্ট arr[j] থেকে বড়
			inv += mid - i + 1
			tmp[k] = arr[j]
			j++
		}
		k++
	}
	for i <= mid {
		tmp[k] = arr[i]
		i++
		k++
	}
	for j <= r {
		tmp[k] = arr[j]
		j++
		k++
	}
	for idx := l; idx <= r; idx++ {
		arr[idx] = tmp[idx]
	}
	return inv
}
