package main

// Graph is adjacency list. Keys are room names.
type Graph map[string][]string

// Copy returns a copy of the graph.
func (g Graph) Copy() Graph {
	out := make(Graph)
	for k, v := range g {
		cp := make([]string, len(v))
		copy(cp, v)
		out[k] = cp
	}
	return out
}

// RemoveNode removes a node and all its edges (for finding node-disjoint paths).
func (g Graph) RemoveNode(name string) {
	delete(g, name)
	for k, list := range g {
		newList := make([]string, 0, len(list))
		for _, w := range list {
			if w != name {
				newList = append(newList, w)
			}
		}
		g[k] = newList
	}
}

// RemoveEdge removes one edge between u and v (one direction from each adjacency list).
func (g Graph) RemoveEdge(u, v string) {
	for i, w := range g[u] {
		if w == v {
			g[u] = append(g[u][:i], g[u][i+1:]...)
			break
		}
	}
	for i, w := range g[v] {
		if w == u {
			g[v] = append(g[v][:i], g[v][i+1:]...)
			break
		}
	}
}

// BFS finds shortest path from start to end. Returns nil if no path.
// Path is slice of room names from start to end (inclusive).
func (g Graph) BFS(start, end string) []string {
	if start == end {
		return []string{start}
	}
	parent := make(map[string]string)
	queue := []string{start}
	parent[start] = ""
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for _, v := range g[u] {
			if _, seen := parent[v]; !seen {
				parent[v] = u
				if v == end {
					// Reconstruct path
					var path []string
					for cur := end; cur != ""; cur = parent[cur] {
						path = append(path, cur)
					}
					// Reverse
					for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
						path[i], path[j] = path[j], path[i]
					}
					return path
				}
				queue = append(queue, v)
			}
		}
	}
	return nil
}

// FindDisjointPaths finds up to maxPaths edge-disjoint paths.
// After each path we remove its edges so the next path shares no tunnel with previous.
func (g Graph) FindDisjointPaths(start, end string, maxPaths int) [][]string {
	gr := g.Copy()
	var paths [][]string
	for i := 0; i < maxPaths; i++ {
		path := gr.BFS(start, end)
		if path == nil {
			break
		}
		paths = append(paths, path)
		// Remove edges of this path so next path is edge-disjoint
		for j := 0; j < len(path)-1; j++ {
			gr.RemoveEdge(path[j], path[j+1])
		}
	}
	return paths
}
