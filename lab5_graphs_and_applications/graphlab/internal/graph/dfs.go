package graph

func (g *Graph) DFS(start int) (TraversalResult, error) {
	if err := g.validateVertex(start); err != nil {
		return TraversalResult{}, err
	}

	visited := make([]bool, g.VertexCount()+1)
	res := TraversalResult{
		Order: make([]int, 0, g.VertexCount()+1),
	}

	g.dfsVisit(start, visited, &res)

	return res, nil
}

func (g *Graph) dfsVisit(
	vertex int,
	visited []bool,
	result *TraversalResult,
) {
	// Whether it's directed or undirected graph, we will only append one edge
	result.Order = append(result.Order, vertex)
	visited[vertex] = true

	for current := g.heads[vertex]; current != nil; current = current.next {
		// temporarily give a shorter name to the number of the current vertex
		v := current.vertex
		if !visited[v] {
			result.TreeEdges = append(result.TreeEdges, Edge{From: vertex, To: v})
			g.dfsVisit(v, visited, result)
		}
	}
}
