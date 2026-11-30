package graphs

// IsBipartite 2-Coloring BFS ব্যবহার করে গ্রাফটি Bipartite কিনা যাচাই করে — O(V+E)
func IsBipartite(adj [][]int) bool {
	color := make([]int, len(adj)) // 0: uncolored, 1: A, -1: B
	for i := range adj {
		if color[i] != 0 {
			continue
		}
		color[i] = 1
		q := []int{i}
		for len(q) > 0 {
			u := q[0]
			q = q[1:]
			for _, v := range adj[u] {
				if color[v] == 0 {
					color[v] = -color[u]
					q = append(q, v)
				} else if color[v] == color[u] {
					return false
				}
			}
		}
	}
	return true
}
