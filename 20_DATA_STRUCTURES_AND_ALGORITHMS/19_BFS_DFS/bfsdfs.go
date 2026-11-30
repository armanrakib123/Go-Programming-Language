package bfsdfs

// NumIslands (DFS Flood Fill) — O(R*C) Time, O(R*C) Space
func NumIslands(grid [][]byte) int {
	if len(grid) == 0 {
		return 0
	}
	rows, cols := len(grid), len(grid[0])
	var dfs func(r, c int)
	dfs = func(r, c int) {
		if r < 0 || r >= rows || c < 0 || c >= cols || grid[r][c] != '1' {
			return
		}
		grid[r][c] = '0'
		dfs(r+1, c)
		dfs(r-1, c)
		dfs(r, c+1)
		dfs(r, c-1)
	}
	count := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] == '1' {
				count++
				dfs(r, c)
			}
		}
	}
	return count
}

// ShortestGridPath (BFS) — '1' হলো বাধা, '0' হলো খোলা পথ
func ShortestGridPath(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	if grid[0][0] == 1 || grid[rows-1][cols-1] == 1 {
		return -1
	}
	type pt struct{ r, c, d int }
	q := []pt{{0, 0, 0}}
	grid[0][0] = 1
	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		if cur.r == rows-1 && cur.c == cols-1 {
			return cur.d
		}
		for _, dir := range dirs {
			nr, nc := cur.r+dir[0], cur.c+dir[1]
			if nr >= 0 && nr < rows && nc >= 0 && nc < cols && grid[nr][nc] == 0 {
				grid[nr][nc] = 1
				q = append(q, pt{nr, nc, cur.d + 1})
			}
		}
	}
	return -1
}
