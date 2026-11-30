// Package backtracking এ N-Queens, Sudoku Solver, Permutations, Combination Sum,
// Generate Parentheses এবং Word Search সমাধান করা হয়েছে।
//
// রান করার কমান্ড: go test -v ./20_DATA_STRUCTURES_AND_ALGORITHMS/10_Backtracking
package backtracking

import "sort"

// SolveNQueens — O(n!) Time, O(n^2) Space
// n x n দাবা বোর্ডে n-টি রানি বসানোর সবগুলো বৈধ কনফিগারেশন রিটার্ন করে।
func SolveNQueens(n int) [][]string {
	if n <= 0 {
		return nil
	}
	cols := make([]bool, n)
	diag1 := make([]bool, 2*n) // r - c + n
	diag2 := make([]bool, 2*n) // r + c
	board := make([][]byte, n)
	for i := range board {
		board[i] = make([]byte, n)
		for j := range board[i] {
			board[i][j] = '.'
		}
	}

	var res [][]string
	var backtrack func(r int)
	backtrack = func(r int) {
		if r == n {
			sol := make([]string, n)
			for i := 0; i < n; i++ {
				sol[i] = string(board[i])
			}
			res = append(res, sol)
			return
		}
		for c := 0; c < n; c++ {
			d1, d2 := r-c+n, r+c
			if cols[c] || diag1[d1] || diag2[d2] {
				continue
			}
			// Choose
			cols[c], diag1[d1], diag2[d2] = true, true, true
			board[r][c] = 'Q'
			// Explore
			backtrack(r + 1)
			// Unchoose
			board[r][c] = '.'
			cols[c], diag1[d1], diag2[d2] = false, false, false
		}
	}

	backtrack(0)
	return res
}

// SolveSudoku — O(9^empty) Time, O(1) Space
// ইন-প্লেস 9x9 সুডোকু বোর্ড সমাধান করে।
func SolveSudoku(board [][]byte) bool {
	if len(board) != 9 {
		return false
	}
	var rows, cols, boxes [9][10]bool
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if board[r][c] != '.' {
				d := int(board[r][c] - '0')
				box := (r/3)*3 + c/3
				rows[r][d], cols[c][d], boxes[box][d] = true, true, true
			}
		}
	}

	var dfs func(pos int) bool
	dfs = func(pos int) bool {
		if pos == 81 {
			return true
		}
		r, c := pos/9, pos%9
		if board[r][c] != '.' {
			return dfs(pos + 1)
		}
		box := (r/3)*3 + c/3
		for d := 1; d <= 9; d++ {
			if rows[r][d] || cols[c][d] || boxes[box][d] {
				continue
			}
			board[r][c] = byte('0' + d)
			rows[r][d], cols[c][d], boxes[box][d] = true, true, true
			if dfs(pos + 1) {
				return true
			}
			board[r][c] = '.'
			rows[r][d], cols[c][d], boxes[box][d] = false, false, false
		}
		return false
	}
	return dfs(0)
}

// PermuteUnique — O(n * n!) Time, O(n) Stack Space
// ডুপ্লিকেট থাকতে পারে এমন অ্যারের সব অনন্য পারমুটেশন তৈরি করে।
func PermuteUnique(nums []int) [][]int {
	arr := append([]int(nil), nums...)
	sort.Ints(arr)
	used := make([]bool, len(arr))
	var res [][]int
	var path []int

	var dfs func()
	dfs = func() {
		if len(path) == len(arr) {
			cp := make([]int, len(path))
			copy(cp, path)
			res = append(res, cp)
			return
		}
		for i := 0; i < len(arr); i++ {
			if used[i] {
				continue
			}
			// ডুপ্লিকেট শাখা ছাঁটাই (pruning)
			if i > 0 && arr[i] == arr[i-1] && !used[i-1] {
				continue
			}
			used[i] = true
			path = append(path, arr[i])
			dfs()
			path = path[:len(path)-1]
			used[i] = false
		}
	}
	dfs()
	return res
}

// CombinationSum — O(2^(target/min)) Time, O(target/min) Space
// একই সংখ্যা একাধিকবার নিয়ে target-এর সমান সব কম্বিনেশন তৈরি করে।
func CombinationSum(candidates []int, target int) [][]int {
	arr := append([]int(nil), candidates...)
	sort.Ints(arr)
	var res [][]int
	var path []int

	var dfs func(start, remain int)
	dfs = func(start, remain int) {
		if remain == 0 {
			cp := make([]int, len(path))
			copy(cp, path)
			res = append(res, cp)
			return
		}
		for i := start; i < len(arr); i++ {
			if arr[i] > remain {
				break // সর্টেড হওয়ায় পরেরগুলোও বড় হবে
			}
			path = append(path, arr[i])
			dfs(i, remain-arr[i])
			path = path[:len(path)-1]
		}
	}
	dfs(0, target)
	return res
}

// GenerateParenthesis — O(4^n / sqrt(n)) Time, O(n) Stack Space
// n জোড়া সুসামঞ্জস্য (valid) বন্ধনী কম্বিনেশন তৈরি করে।
func GenerateParenthesis(n int) []string {
	if n <= 0 {
		return nil
	}
	var res []string
	buf := make([]byte, 0, 2*n)
	var dfs func(open, close int)
	dfs = func(open, close int) {
		if len(buf) == 2*n {
			res = append(res, string(buf))
			return
		}
		if open < n {
			buf = append(buf, '(')
			dfs(open+1, close)
			buf = buf[:len(buf)-1]
		}
		if close < open {
			buf = append(buf, ')')
			dfs(open, close+1)
			buf = buf[:len(buf)-1]
		}
	}
	dfs(0, 0)
	return res
}

// WordSearch — O(M * N * 3^L) Time, O(L) Space
// 2D গ্রিডে পাশাপাশি (উপর/নিচ/বাম/ডান) ঘর দিয়ে শব্দটি গঠন করা যায় কিনা।
func WordSearch(board [][]byte, word string) bool {
	if len(word) == 0 {
		return true
	}
	if len(board) == 0 || len(board[0]) == 0 {
		return false
	}
	rows, cols := len(board), len(board[0])

	var dfs func(r, c, idx int) bool
	dfs = func(r, c, idx int) bool {
		if idx == len(word) {
			return true
		}
		if r < 0 || r >= rows || c < 0 || c >= cols || board[r][c] != word[idx] {
			return false
		}
		saved := board[r][c]
		board[r][c] = '#' // ভিজিটেড মার্ক
		found := dfs(r+1, c, idx+1) ||
			dfs(r-1, c, idx+1) ||
			dfs(r, c+1, idx+1) ||
			dfs(r, c-1, idx+1)
		board[r][c] = saved // ব্যাকট্র্যাক
		return found
	}

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if board[r][c] == word[0] && dfs(r, c, 0) {
				return true
			}
		}
	}
	return false
}
