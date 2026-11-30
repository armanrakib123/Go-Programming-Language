// Package googletagged-এ Google ইন্টারভিউয়ের সবচেয়ে পরিচিত প্রবলেমগুলোর
// প্রোডাকশন-মানের Idiomatic Go সমাধান ও বিস্তারিত ব্যাখ্যা রয়েছে।
//
// রান করার কমান্ড: go test -v ./37_GOOGLE_FAANG_CODING_INTERVIEWS/02_Google_Tagged_Problems/...
package googletagged

import (
	"container/heap"
	"sort"
)

// ============================================================================
// ১. Logger Rate Limiter (Memory-Safe & Thread-Aware Design)
// ============================================================================
// প্রশ্ন: একই মেসেজ ১০ সেকেন্ডের মধ্যে একবারের বেশি প্রিন্ট করা যাবে না।
// গুগল ফলো-আপ: শুধু map রাখলে মেমোরি অনন্তকাল বাড়বে! তবে বেসিক O(1) অ্যাপ্রোচ হলো
// ম্যাপে সর্বশেষ প্রিন্ট হওয়া টাইমস্ট্যাম্প রাখা, এবং প্রয়োজনে পুরনো এন্ট্রি প্রুন (prune) করা।

type Logger struct {
	lastPrinted map[string]int
}

func NewLogger() *Logger {
	return &Logger{
		lastPrinted: make(map[string]int),
	}
}

// ShouldPrintMessage O(1) টাইমে বলে দেয় মেসেজটি প্রিন্ট করা যাবে কিনা।
// এজ-কেস: timestamp যদি আগের চেয়ে ছোট বা সমান হয় তবুও (timestamp < prev+10) সঠিক থাকে।
func (l *Logger) ShouldPrintMessage(timestamp int, message string) bool {
	if prev, exists := l.lastPrinted[message]; exists && timestamp < prev+10 {
		return false
	}
	l.lastPrinted[message] = timestamp
	return true
}

// ============================================================================
// ২. Snapshot Array (Space-Efficient Versioned Storage)
// ============================================================================
// প্রশ্ন: Set(index, val), Snap() -> snapID, Get(index, snapID)।
// গুগল অ্যাপ্রোচ: প্রতি স্ন্যাপশটে পুরো অ্যারের কপি নিলে O(N * S) মেমোরি নষ্ট হয়।
// পরিবর্তে প্রতিটি ইনডেক্সে কেবল পরিবর্তনগুলোর ইতিহাস `[]snapEntry{snapID, val}` রাখি
// এবং Get()-এ Binary Search (`sort.Search`) চালাই -> O(log S) টাইম।

type snapEntry struct {
	snapID int
	val    int
}

type SnapshotArray struct {
	curSnap int
	history [][]snapEntry
}

func NewSnapshotArray(length int) *SnapshotArray {
	hist := make([][]snapEntry, length)
	for i := range hist {
		// ডিফল্ট মান ০ হিসেবে snapID 0-এ ইনিশিয়ালাইজড থাকে
		hist[i] = []snapEntry{{snapID: 0, val: 0}}
	}
	return &SnapshotArray{history: hist}
}

func (sa *SnapshotArray) Set(index, val int) {
	entries := sa.history[index]
	last := &entries[len(entries)-1]
	if last.snapID == sa.curSnap {
		// একই স্ন্যাপশটে একাধিক Set হলে ওভাররাইট করি, অযথা স্লাইস বাড়াই না
		last.val = val
		return
	}
	sa.history[index] = append(entries, snapEntry{snapID: sa.curSnap, val: val})
}

func (sa *SnapshotArray) Snap() int {
	id := sa.curSnap
	sa.curSnap++
	return id
}

func (sa *SnapshotArray) Get(index, snapID int) int {
	entries := sa.history[index]
	// Upper Bound Binary Search: প্রথম যে এন্ট্রির snapID > snapID, তার আগেরটিই উত্তর।
	idx := sort.Search(len(entries), func(i int) bool {
		return entries[i].snapID > snapID
	})
	return entries[idx-1].val
}

// ============================================================================
// ৩. Evaluate Division (Weighted Directed Graph + BFS)
// ============================================================================
// প্রশ্ন: equations যেমন [["a","b"],["b","c"]], values=[2.0, 3.0] মানে a/b=2, b/c=3।
// queries = [["a","c"]] -> 6.0। অজানা ভেরিয়েবল বা পথ না থাকলে -1.0।
// কমপ্লেক্সিটি: গ্রাফ তৈরি O(E), প্রতিটি কোয়েরি O(V + E)।

type divEdge struct {
	to     string
	weight float64
}

func CalcEquation(equations [][]string, values []float64, queries [][]string) []float64 {
	graph := make(map[string][]divEdge)
	for i, eq := range equations {
		u, v, w := eq[0], eq[1], values[i]
		graph[u] = append(graph[u], divEdge{to: v, weight: w})
		graph[v] = append(graph[v], divEdge{to: u, weight: 1.0 / w})
	}

	bfs := func(src, dst string) float64 {
		if _, ok := graph[src]; !ok {
			return -1.0
		}
		if _, ok := graph[dst]; !ok {
			return -1.0
		}
		if src == dst {
			return 1.0
		}

		type state struct {
			node string
			prod float64
		}
		visited := map[string]bool{src: true}
		queue := []state{{node: src, prod: 1.0}}

		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			if cur.node == dst {
				return cur.prod
			}
			for _, edge := range graph[cur.node] {
				if !visited[edge.to] {
					visited[edge.to] = true
					queue = append(queue, state{node: edge.to, prod: cur.prod * edge.weight})
				}
			}
		}
		return -1.0
	}

	res := make([]float64, len(queries))
	for i, q := range queries {
		res[i] = bfs(q[0], q[1])
	}
	return res
}

// ============================================================================
// ৪. Merge Intervals & MyCalendar I
// ============================================================================

// MergeIntervals ওভারল্যাপিং ইন্টারভালগুলো মার্জ করে।
// টাইম: O(N log N) সর্টিংয়ের জন্য, স্পেস: O(N)।
func MergeIntervals(intervals [][]int) [][]int {
	if len(intervals) <= 1 {
		return intervals
	}
	sort.Slice(intervals, func(i, j int) bool {
		if intervals[i][0] == intervals[j][0] {
			return intervals[i][1] < intervals[j][1]
		}
		return intervals[i][0] < intervals[j][0]
	})

	merged := [][]int{{intervals[0][0], intervals[0][1]}}
	for _, iv := range intervals[1:] {
		last := merged[len(merged)-1]
		if iv[0] <= last[1] {
			if iv[1] > last[1] {
				last[1] = iv[1]
			}
		} else {
			merged = append(merged, []int{iv[0], iv[1]})
		}
	}
	return merged
}

// MyCalendar ডাবল বুকিং না করে ইভেন্ট বুক করে।
// ফলো-আপ স্কেলিং: এখানে O(N) চেক, তবে বেশি ইনসার্ট থাকলে Binary Search Tree (O(log N)) ব্যবহার করা হয়।
type MyCalendar struct {
	events [][2]int
}

func NewMyCalendar() *MyCalendar {
	return &MyCalendar{}
}

func (c *MyCalendar) Book(start, end int) bool {
	for _, ev := range c.events {
		// দুটি হাফ-ওপেন ইন্টারভাল [s1, e1) এবং [s2, e2) ওভারল্যাপ করে যদি max(s1, s2) < min(e1, e2)
		if start < ev[1] && ev[0] < end {
			return false
		}
	}
	c.events = append(c.events, [2]int{start, end})
	return true
}

// ============================================================================
// ৫. Shortest Path in a Grid with Obstacles Elimination (LeetCode 1293)
// ============================================================================
// গ্রিডের (0,0) থেকে (m-1, n-1)-এ পৌঁছানোর ন্যূনতম স্টেপ, যেখানে সর্বোচ্চ k-টি বাধা (1) ভাঙা যাবে।
//
// গুগল অপ্টিমাইজেশন:
// ১. যদি k >= (m - 1) + (n - 1) হয়, তবে ম্যানহাটন ডিস্ট্যান্সই উত্তর -> O(1)!
// ২. সাধারণ visited[r][c][remK] না রেখে `bestRem[r][c]` রাখি (সর্বোচ্চ কত remK নিয়ে এখানে এসেছি)।
//    যদি আগে বেশি বা সমান remK নিয়ে এসে থাকি, তবে নতুন পাথ কখনো ভালো হতে পারে না!
// টাইম: O(M * N * K), স্পেস: O(M * N)।

func ShortestPathWithObstacles(grid [][]int, k int) int {
	m, n := len(grid), len(grid[0])
	if m == 1 && n == 1 {
		return 0
	}
	if k >= m+n-2 {
		return m + n - 2
	}

	bestRem := make([][]int, m)
	for i := range bestRem {
		bestRem[i] = make([]int, n)
		for j := range bestRem[i] {
			bestRem[i][j] = -1
		}
	}

	type node struct {
		r, c, rem, steps int
	}
	bestRem[0][0] = k
	queue := []node{{0, 0, k, 0}}
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for _, d := range dirs {
			nr, nc := cur.r+d[0], cur.c+d[1]
			if nr < 0 || nr >= m || nc < 0 || nc >= n {
				continue
			}
			if nr == m-1 && nc == n-1 {
				return cur.steps + 1
			}
			nRem := cur.rem - grid[nr][nc]
			if nRem < 0 || nRem <= bestRem[nr][nc] {
				continue
			}
			bestRem[nr][nc] = nRem
			queue = append(queue, node{nr, nc, nRem, cur.steps + 1})
		}
	}
	return -1
}

// ============================================================================
// ৬. Find Median from Data Stream (Two Heaps)
// ============================================================================
// lower: Max-Heap (ছোট অর্ধেক সংখ্যাগুলো রাখে)
// upper: Min-Heap (বড় অর্ধেক সংখ্যাগুলো রাখে)
// ইনভ্যারিয়েন্ট: len(lower) == len(upper) অথবা len(lower) == len(upper) + 1।
// AddNum: O(log N), FindMedian: O(1)।

type minH []int

func (h minH) Len() int           { return len(h) }
func (h minH) Less(i, j int) bool { return h[i] < h[j] }
func (h minH) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minH) Push(x any)        { *h = append(*h, x.(int)) }
func (h *minH) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

type maxH []int

func (h maxH) Len() int           { return len(h) }
func (h maxH) Less(i, j int) bool { return h[i] > h[j] }
func (h maxH) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *maxH) Push(x any)        { *h = append(*h, x.(int)) }
func (h *maxH) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

type MedianFinder struct {
	lower *maxH
	upper *minH
}

func NewMedianFinder() *MedianFinder {
	l, u := &maxH{}, &minH{}
	heap.Init(l)
	heap.Init(u)
	return &MedianFinder{lower: l, upper: u}
}

func (mf *MedianFinder) AddNum(num int) {
	heap.Push(mf.lower, num)
	// lower-এর সর্বোচ্চ সংখ্যাকে upper-এ পাঠাই যাতে ক্রম ঠিক থাকে
	heap.Push(mf.upper, heap.Pop(mf.lower))
	// সাইজ ব্যালেন্সিং
	if mf.upper.Len() > mf.lower.Len() {
		heap.Push(mf.lower, heap.Pop(mf.upper))
	}
}

func (mf *MedianFinder) FindMedian() float64 {
	if mf.lower.Len() > mf.upper.Len() {
		return float64((*mf.lower)[0])
	}
	return float64((*mf.lower)[0]+(*mf.upper)[0]) / 2.0
}
