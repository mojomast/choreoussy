package choreo

// Node represents a package in the dependency graph.
type Node struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Depth   int    `json:"depth"`
}

// Edge represents a dependency relationship.
type Edge struct {
	Source string `json:"source"`
	Target string `json:"target"`
}

// Graph is the dependency graph.
type Graph struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

// AdjacencyList builds an outgoing adjacency list from the graph edges.
func (g Graph) AdjacencyList() map[string][]string {
	adj := make(map[string][]string, len(g.Nodes))
	for _, n := range g.Nodes {
		adj[n.Name] = []string{}
	}
	for _, e := range g.Edges {
		adj[e.Source] = append(adj[e.Source], e.Target)
	}
	return adj
}

// ReverseAdjacencyList builds an incoming adjacency list.
func (g Graph) ReverseAdjacencyList() map[string][]string {
	adj := make(map[string][]string, len(g.Nodes))
	for _, n := range g.Nodes {
		adj[n.Name] = []string{}
	}
	for _, e := range g.Edges {
		adj[e.Target] = append(adj[e.Target], e.Source)
	}
	return adj
}

// TransitiveClosure returns, for each node, the set of all nodes reachable from it.
func (g Graph) TransitiveClosure() map[string]map[string]struct{} {
	adj := g.AdjacencyList()
	closure := make(map[string]map[string]struct{}, len(g.Nodes))
	for _, n := range g.Nodes {
		closure[n.Name] = make(map[string]struct{})
		visited := make(map[string]struct{})
		stack := []string{n.Name}
		for len(stack) > 0 {
			curr := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if _, ok := visited[curr]; ok {
				continue
			}
			visited[curr] = struct{}{}
			if curr != n.Name {
				closure[n.Name][curr] = struct{}{}
			}
			for _, next := range adj[curr] {
				if _, ok := visited[next]; !ok {
					stack = append(stack, next)
				}
			}
		}
	}
	return closure
}

// ReachableCount returns the number of nodes reachable from start.
func (g Graph) ReachableCount(start string) int {
	adj := g.AdjacencyList()
	visited := make(map[string]struct{})
	stack := []string{start}
	for len(stack) > 0 {
		curr := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if _, ok := visited[curr]; ok {
			continue
		}
		visited[curr] = struct{}{}
		for _, next := range adj[curr] {
			if _, ok := visited[next]; !ok {
				stack = append(stack, next)
			}
		}
	}
	// exclude start itself
	delete(visited, start)
	return len(visited)
}
