// Package microsofttagged-এ Microsoft ইন্টারভিউয়ের ক্ল্যাসিক ৪টি প্রবলেমের
// পরিষ্কার ও এজ-কেস সেফ Go সমাধান রয়েছে।
//
// রান করার কমান্ড: go test -v ./37_GOOGLE_FAANG_CODING_INTERVIEWS/05_Microsoft_Tagged_Problems/...
package microsofttagged

import (
	"strconv"
	"strings"
)

// ============================================================================
// ১. Spiral Matrix (Boundary Shrinking)
// ============================================================================

func SpiralOrder(matrix [][]int) []int {
	if len(matrix) == 0 || len(matrix[0]) == 0 {
		return nil
	}
	top, bottom := 0, len(matrix)-1
	left, right := 0, len(matrix[0])-1
	res := make([]int, 0, len(matrix)*len(matrix[0]))

	for top <= bottom && left <= right {
		for c := left; c <= right; c++ {
			res = append(res, matrix[top][c])
		}
		top++

		for r := top; r <= bottom; r++ {
			res = append(res, matrix[r][right])
		}
		right--

		if top <= bottom {
			for c := right; c >= left; c-- {
				res = append(res, matrix[bottom][c])
			}
			bottom--
		}

		if left <= right {
			for r := bottom; r >= top; r-- {
				res = append(res, matrix[r][left])
			}
			left++
		}
	}
	return res
}

// ============================================================================
// ২. Copy List with Random Pointer (O(1) Extra Space Interweaving)
// ============================================================================
// ধাপ ১: প্রতিটি নোডের ঠিক পরেই তার ক্লোন ইনসার্ট করি: A -> A' -> B -> B'
// ধাপ ২: A'.Random = A.Random.Next সেট করি।
// ধাপ ৩: অরিজিনাল ও ক্লোন লিস্ট আলাদা করি।

type RandomNode struct {
	Val    int
	Next   *RandomNode
	Random *RandomNode
}

func CopyRandomList(head *RandomNode) *RandomNode {
	if head == nil {
		return nil
	}

	// পাস ১: ক্লোন ইন্টারলিভিং
	for cur := head; cur != nil; {
		clone := &RandomNode{Val: cur.Val, Next: cur.Next}
		cur.Next = clone
		cur = clone.Next
	}

	// পাস ২: Random পয়েন্টার সেট করা
	for cur := head; cur != nil; cur = cur.Next.Next {
		if cur.Random != nil {
			cur.Next.Random = cur.Random.Next
		}
	}

	// পাস ৩: লিস্ট দুটি আলাদা করা (মূল লিস্ট অক্ষুণ্ণ রেখে)
	cloneHead := head.Next
	for cur := head; cur != nil; {
		clone := cur.Next
		cur.Next = clone.Next
		if clone.Next != nil {
			clone.Next = clone.Next.Next
		}
		cur = cur.Next
	}
	return cloneHead
}

// ============================================================================
// ৩. Serialize and Deserialize Binary Tree (Pre-order DFS)
// ============================================================================

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

type Codec struct{}

func NewCodec() *Codec {
	return &Codec{}
}

func (c *Codec) Serialize(root *TreeNode) string {
	var sb strings.Builder
	var dfs func(n *TreeNode)
	dfs = func(n *TreeNode) {
		if n == nil {
			sb.WriteString("#,")
			return
		}
		sb.WriteString(strconv.Itoa(n.Val))
		sb.WriteByte(',')
		dfs(n.Left)
		dfs(n.Right)
	}
	dfs(root)
	return sb.String()
}

func (c *Codec) Deserialize(data string) *TreeNode {
	tokens := strings.Split(strings.TrimSuffix(data, ","), ",")
	idx := 0
	var build func() *TreeNode
	build = func() *TreeNode {
		if idx >= len(tokens) || tokens[idx] == "#" || tokens[idx] == "" {
			idx++
			return nil
		}
		val, _ := strconv.Atoi(tokens[idx])
		idx++
		return &TreeNode{
			Val:   val,
			Left:  build(),
			Right: build(),
		}
	}
	return build()
}

// ============================================================================
// ৪. Search in Rotated Sorted Array (O(log N))
// ============================================================================
// ইনভ্যারিয়েন্ট: যেকোনো mid-এর বাম অর্ধেক অথবা ডান অর্ধেক — অন্তত একটি অংশ অবশ্যই sorted!

func SearchRotated(nums []int, target int) int {
	left, right := 0, len(nums)-1
	for left <= right {
		mid := left + (right-left)/2
		if nums[mid] == target {
			return mid
		}

		// বাম অংশ [left..mid] সর্টেড কিনা
		if nums[left] <= nums[mid] {
			if nums[left] <= target && target < nums[mid] {
				right = mid - 1
			} else {
				left = mid + 1
			}
		} else {
			// ডান অংশ [mid..right] সর্টেড
			if nums[mid] < target && target <= nums[right] {
				left = mid + 1
			} else {
				right = mid - 1
			}
		}
	}
	return -1
}
