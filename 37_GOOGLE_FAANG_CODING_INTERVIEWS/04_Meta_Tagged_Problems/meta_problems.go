// Package metatagged-এ Meta (Facebook) ইন্টারভিউয়ের টপ ৫টি প্রবলেমের
// বাগ-ফ্রি, দ্রুত ও অপ্টিমাল Go সমাধান দেওয়া হয়েছে।
//
// রান করার কমান্ড: go test -v ./37_GOOGLE_FAANG_CODING_INTERVIEWS/04_Meta_Tagged_Problems/...
package metatagged

import "strings"

// ============================================================================
// ১. Valid Palindrome II (সর্বোচ্চ ১টি ক্যারেক্টার বাদ দিয়ে প্যালিনড্রোম)
// ============================================================================

func ValidPalindrome(s string) bool {
	isPalin := func(l, r int) bool {
		for l < r {
			if s[l] != s[r] {
				return false
			}
			l++
			r--
		}
		return true
	}

	l, r := 0, len(s)-1
	for l < r {
		if s[l] != s[r] {
			// বাম দিকেরটি বাদ দেব নাকি ডান দিকেরটি — যেকোনো একটি মিললেই true
			return isPalin(l+1, r) || isPalin(l, r-1)
		}
		l++
		r--
	}
	return true
}

// ============================================================================
// ২. Lowest Common Ancestor of a Binary Tree
// ============================================================================

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// LowestCommonAncestor পোস্ট-অর্ডার DFS দিয়ে O(N) টাইমে LCA বের করে।
// এজ-কেস: p বা q যদি অন্যটির অ্যানসেস্টর হয়, তবে উপরের নোডটিই সরাসরি রিটার্ন হয়।
func LowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	if root == nil || root == p || root == q {
		return root
	}
	left := LowestCommonAncestor(root.Left, p, q)
	right := LowestCommonAncestor(root.Right, p, q)
	if left != nil && right != nil {
		return root // p ও q দুই পাশে আছে -> বর্তমান root-ই LCA
	}
	if left != nil {
		return left
	}
	return right
}

// ============================================================================
// ৩. Subarray Sum Equals K (Prefix Sum + Hash Map)
// ============================================================================
// মেটা ইন্টারভিউয়ের সবচেয়ে কমন প্রশ্ন!
// সতর্কতা: নেগেটিভ সংখ্যা থাকতে পারে, তাই Sliding Window কাজ করবে না।
// সূত্র: যদি currentSum - k আগে prefixCount-এ থাকে, তবে সেই কয়টি সাব-অ্যারের যোগফল k।

func SubarraySum(nums []int, k int) int {
	prefixCount := map[int]int{0: 1} // খালি প্রিফিক্সের যোগফল 0 একবার দেখা হয়েছে
	curSum, count := 0, 0

	for _, n := range nums {
		curSum += n
		if freq, ok := prefixCount[curSum-k]; ok {
			count += freq
		}
		prefixCount[curSum]++
	}
	return count
}

// ============================================================================
// ৪. Binary Tree Vertical Order Traversal (BFS without Sorting!)
// ============================================================================
// সাধারণ DFS করলে টপ-টু-বটম অর্ডার নষ্ট হয় এবং কলাম ম্যাপ সর্ট করলে O(N log N) লাগে।
// কৌশল: BFS চালাই এবং minCol, maxCol ট্র্যাক করি -> পুরোপুরি O(N) টাইম!

func VerticalOrder(root *TreeNode) [][]int {
	if root == nil {
		return nil
	}

	type item struct {
		node *TreeNode
		col  int
	}
	cols := make(map[int][]int)
	queue := []item{{node: root, col: 0}}
	minCol, maxCol := 0, 0

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		cols[cur.col] = append(cols[cur.col], cur.node.Val)
		if cur.col < minCol {
			minCol = cur.col
		}
		if cur.col > maxCol {
			maxCol = cur.col
		}

		if cur.node.Left != nil {
			queue = append(queue, item{node: cur.node.Left, col: cur.col - 1})
		}
		if cur.node.Right != nil {
			queue = append(queue, item{node: cur.node.Right, col: cur.col + 1})
		}
	}

	res := make([][]int, 0, maxCol-minCol+1)
	for c := minCol; c <= maxCol; c++ {
		res = append(res, cols[c])
	}
	return res
}

// ============================================================================
// ৫. Minimum Remove to Make Valid Parentheses
// ============================================================================
// স্ট্যাক দিয়ে অপ্রয়োজনীয় ')' বাদ দেই, এবং শেষে স্ট্যাকে থেকে যাওয়া বাড়তি '(' মার্ক করে বাদ দেই।
// টাইম: O(N), স্পেস: O(N)।

func MinRemoveToMakeValid(s string) string {
	b := []byte(s)
	var openStack []int

	for i, ch := range b {
		if ch == '(' {
			openStack = append(openStack, i)
		} else if ch == ')' {
			if len(openStack) > 0 {
				openStack = openStack[:len(openStack)-1]
			} else {
				b[i] = '*' // অবৈধ ')' চিহ্নিত করি
			}
		}
	}

	for _, idx := range openStack {
		b[idx] = '*' // অবৈধ '(' চিহ্নিত করি
	}

	var sb strings.Builder
	sb.Grow(len(b))
	for _, ch := range b {
		if ch != '*' {
			sb.WriteByte(ch)
		}
	}
	return sb.String()
}
