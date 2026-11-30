package mockinterviews

// ShortestPathWithObstacles (Google Favorite BFS with State) — O(R*C*K)
func ShortestPathWithObstacles(grid [][]int, k int) int {
	rows, cols := len(grid), len(grid[0])
	if rows == 1 && cols == 1 {
		return 0
	}
	maxRem := make([][]int, rows)
	for i := range maxRem {
		maxRem[i] = make([]int, cols)
		for j := range maxRem[i] {
			maxRem[i][j] = -1
		}
	}
	type state struct{ r, c, rem, steps int }
	q := []state{{0, 0, k, 0}}
	maxRem[0][0] = k
	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		for _, d := range dirs {
			nr, nc := cur.r+d[0], cur.c+d[1]
			if nr < 0 || nr >= rows || nc < 0 || nc >= cols {
				continue
			}
			nRem := cur.rem - grid[nr][nc]
			if nRem < 0 || nRem <= maxRem[nr][nc] {
				continue
			}
			if nr == rows-1 && nc == cols-1 {
				return cur.steps + 1
			}
			maxRem[nr][nc] = nRem
			q = append(q, state{nr, nc, nRem, cur.steps + 1})
		}
	}
	return -1
}
