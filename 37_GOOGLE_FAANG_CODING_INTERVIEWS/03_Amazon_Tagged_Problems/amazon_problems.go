// Package amazontagged-এ Amazon ইন্টারভিউয়ের সবচেয়ে জনপ্রিয় ৬টি প্রবলেমের
// অপ্টিমাল Go সমাধান ও বাংলা ব্যাখ্যা দেওয়া হয়েছে।
//
// রান করার কমান্ড: go test -v ./37_GOOGLE_FAANG_CODING_INTERVIEWS/03_Amazon_Tagged_Problems/...
package amazontagged

import (
	"cmp"
	"container/heap"
	"slices"
	"strings"
)

// ============================================================================
// ১. Rotting Oranges (Multi-Source BFS)
// ============================================================================
// 0 = ফাঁকা, 1 = তাজা কমলা, 2 = পচা কমলা। প্রতি মিনিটে পচা কমলার ৪ পাশের তাজা কমলা পচে যায়।
// শুরুতে সব পচা কমলা একসাথে কিউতে ঢুকিয়ে লেভেল-বাই-লেভেল BFS চালাতে হয়।

func OrangesRotting(grid [][]int) int {
	if len(grid) == 0 {
		return 0
	}
	m, n := len(grid), len(grid[0])
	fresh := 0
	var queue [][2]int

	for r := 0; r < m; r++ {
		for c := 0; c < n; c++ {
			if grid[r][c] == 2 {
				queue = append(queue, [2]int{r, c})
			} else if grid[r][c] == 1 {
				fresh++
			}
		}
	}
	if fresh == 0 {
		return 0
	}

	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	minutes := 0

	for len(queue) > 0 && fresh > 0 {
		size := len(queue)
		for i := 0; i < size; i++ {
			cur := queue[0]
			queue = queue[1:]
			for _, d := range dirs {
				nr, nc := cur[0]+d[0], cur[1]+d[1]
				if nr >= 0 && nr < m && nc >= 0 && nc < n && grid[nr][nc] == 1 {
					grid[nr][nc] = 2
					fresh--
					queue = append(queue, [2]int{nr, nc})
				}
			}
		}
		minutes++
	}

	if fresh > 0 {
		return -1
	}
	return minutes
}

// ============================================================================
// ২. Top K Frequent Elements (Bucket Sort — O(N) Time!)
// ============================================================================
// ফ্রিকোয়েন্সি সর্বোচ্চ N হতে পারে। তাই `buckets[freq]` বানিয়ে পেছন থেকে K-টি সংখ্যা নিলেই O(N)!

func TopKFrequent(nums []int, k int) []int {
	freq := make(map[int]int)
	for _, n := range nums {
		freq[n]++
	}

	buckets := make([][]int, len(nums)+1)
	for num, count := range freq {
		buckets[count] = append(buckets[count], num)
	}

	res := make([]int, 0, k)
	for count := len(buckets) - 1; count >= 1 && len(res) < k; count-- {
		for _, num := range buckets[count] {
			res = append(res, num)
			if len(res) == k {
				break
			}
		}
	}
	return res
}

// ============================================================================
// ৩. Number of Islands (In-place DFS)
// ============================================================================
// গ্রিডের '1' দেখলে কাউন্ট বাড়িয়ে DFS দিয়ে সংযুক্ত সব '1'-কে '0' করে দিই (সিন্কিং আইল্যান্ড)।
// সতর্কতা: ইনপুট গ্রিড মিউটেট না করতে চাইলে আলাদা visited বা কপি ব্যবহার করতে হবে।

func NumIslands(grid [][]byte) int {
	if len(grid) == 0 {
		return 0
	}
	m, n := len(grid), len(grid[0])
	var dfs func(r, c int)
	dfs = func(r, c int) {
		if r < 0 || r >= m || c < 0 || c >= n || grid[r][c] != '1' {
			return
		}
		grid[r][c] = '0'
		dfs(r+1, c)
		dfs(r-1, c)
		dfs(r, c+1)
		dfs(r, c-1)
	}

	islands := 0
	for r := 0; r < m; r++ {
		for c := 0; c < n; c++ {
			if grid[r][c] == '1' {
				islands++
				dfs(r, c)
			}
		}
	}
	return islands
}

// ============================================================================
// ৪. Reorder Data in Log Files (Custom Stable Sort)
// ============================================================================
// নিয়ম:
// ১. Letter-logs সবসময় Digit-logs-এর আগে থাকবে।
// ২. Letter-logs কনটেন্ট অনুযায়ী lexicographically সর্ট হবে; সমান হলে identifier অনুযায়ী।
// ৩. Digit-logs তাদের মূল রিলেটিভ অর্ডার বজায় রাখবে (`slices.SortStableFunc`)।

func ReorderLogFiles(logs []string) []string {
	out := slices.Clone(logs)
	slices.SortStableFunc(out, func(a, b string) int {
		idA, bodyA, _ := strings.Cut(a, " ")
		idB, bodyB, _ := strings.Cut(b, " ")

		isDigA := bodyA[0] >= '0' && bodyA[0] <= '9'
		isDigB := bodyB[0] >= '0' && bodyB[0] <= '9'

		if !isDigA && !isDigB {
			if c := cmp.Compare(bodyA, bodyB); c != 0 {
				return c
			}
			return cmp.Compare(idA, idB)
		}
		if !isDigA && isDigB {
			return -1
		}
		if isDigA && !isDigB {
			return 1
		}
		return 0 // দুটিই digit-log: মূল অর্ডার অটুট থাকবে
	})
	return out
}

// ============================================================================
// ৫. Merge K Sorted Lists (Min-Heap)
// ============================================================================

type ListNode struct {
	Val  int
	Next *ListNode
}

type nodeHeap []*ListNode

func (h nodeHeap) Len() int           { return len(h) }
func (h nodeHeap) Less(i, j int) bool { return h[i].Val < h[j].Val }
func (h nodeHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *nodeHeap) Push(x any)        { *h = append(*h, x.(*ListNode)) }
func (h *nodeHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

func MergeKLists(lists []*ListNode) *ListNode {
	h := &nodeHeap{}
	heap.Init(h)
	for _, head := range lists {
		if head != nil {
			heap.Push(h, head)
		}
	}

	dummy := &ListNode{}
	tail := dummy
	for h.Len() > 0 {
		smallest := heap.Pop(h).(*ListNode)
		tail.Next = smallest
		tail = tail.Next
		if smallest.Next != nil {
			heap.Push(h, smallest.Next)
		}
	}
	return dummy.Next
}

// ============================================================================
// ৬. Course Schedule (Kahn's Algorithm — Topological Sort / Cycle Detection)
// ============================================================================
// prerequisites[i] = [course, prereq] -> prereq শেষ করে course নিতে হবে।
// সাইকেল না থাকলে (visitedCount == numCourses) সব কোর্স সম্পন্ন করা সম্ভব।

func CanFinish(numCourses int, prerequisites [][]int) bool {
	adj := make([][]int, numCourses)
	inDegree := make([]int, numCourses)

	for _, p := range prerequisites {
		course, pre := p[0], p[1]
		adj[pre] = append(adj[pre], course)
		inDegree[course]++
	}

	var queue []int
	for c := 0; c < numCourses; c++ {
		if inDegree[c] == 0 {
			queue = append(queue, c)
		}
	}

	completed := 0
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		completed++
		for _, next := range adj[cur] {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	return completed == numCourses
}
