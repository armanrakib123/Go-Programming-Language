package toposort

// FindOrder (Kahn's Algorithm) — O(V + E) Time, O(V + E) Space
// prerequisites[i] = [course, prereq] => prereq আগে করতে হবে
func FindOrder(numCourses int, prerequisites [][]int) []int {
	adj := make([][]int, numCourses)
	indeg := make([]int, numCourses)
	for _, p := range prerequisites {
		course, pre := p[0], p[1]
		adj[pre] = append(adj[pre], course)
		indeg[course]++
	}
	var q []int
	for i := 0; i < numCourses; i++ {
		if indeg[i] == 0 {
			q = append(q, i)
		}
	}
	var order []int
	for len(q) > 0 {
		u := q[0]
		q = q[1:]
		order = append(order, u)
		for _, v := range adj[u] {
			indeg[v]--
			if indeg[v] == 0 {
				q = append(q, v)
			}
		}
	}
	if len(order) != numCourses {
		return nil // Cycle detected
	}
	return order
}
