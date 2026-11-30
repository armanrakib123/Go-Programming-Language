package backtracking

import "testing"

func TestSolveNQueens(t *testing.T) {
	if got := len(SolveNQueens(4)); got != 2 {
		t.Fatalf("N=4: got %d solutions, want 2", got)
	}
	if got := len(SolveNQueens(1)); got != 1 {
		t.Fatalf("N=1: got %d solutions, want 1", got)
	}
	if got := len(SolveNQueens(2)); got != 0 {
		t.Fatalf("N=2: got %d solutions, want 0", got)
	}
}

func TestSolveSudoku(t *testing.T) {
	board := [][]byte{
		[]byte("53..7...."),
		[]byte("6..195..."),
		[]byte(".98....6."),
		[]byte("8...6...3"),
		[]byte("4..8.3..1"),
		[]byte("7...2...6"),
		[]byte(".6....28."),
		[]byte("...419..5"),
		[]byte("....8..79"),
	}
	if !SolveSudoku(board) {
		t.Fatal("expected sudoku to be solvable")
	}
	if string(board[0]) != "534678912" {
		t.Fatalf("unexpected first row: %s", string(board[0]))
	}
}

func TestPermuteUnique(t *testing.T) {
	got := PermuteUnique([]int{1, 1, 2})
	if len(got) != 3 {
		t.Fatalf("expected 3 unique permutations, got %d", len(got))
	}
}

func TestCombinationSum(t *testing.T) {
	got := CombinationSum([]int{2, 3, 6, 7}, 7)
	if len(got) != 2 {
		t.Fatalf("expected 2 combinations, got %v", got)
	}
}

func TestGenerateParenthesis(t *testing.T) {
	got := GenerateParenthesis(3)
	if len(got) != 5 {
		t.Fatalf("expected 5 valid parentheses, got %d", len(got))
	}
}

func TestWordSearch(t *testing.T) {
	board := [][]byte{
		{'A', 'B', 'C', 'E'},
		{'S', 'F', 'C', 'S'},
		{'A', 'D', 'E', 'E'},
	}
	if !WordSearch(board, "ABCCED") {
		t.Fatal("expected true for ABCCED")
	}
	if WordSearch(board, "ABCB") {
		t.Fatal("expected false for ABCB")
	}
}
