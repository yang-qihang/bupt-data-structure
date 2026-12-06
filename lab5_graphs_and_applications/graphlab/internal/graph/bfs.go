package graph

func (g *Graph) BFS(start int) (TraversalResult, error) {

	if err := g.validateVertex(start); err != nil {
		return TraversalResult{}, err
	}

	// len = 0
	// cap = g.vertexCount
	queue := make([]int, 0, g.vertexCount)
	head := 0
	visited := make([]bool, g.vertexCount+1)

	queue = append(queue, start)
	visited[start] = true

	var result TraversalResult

	// Te slice grows when enqueuing, but we don't remove elements
	// or reslice when dequeuing
	for head < len(queue) {
		// Dequeue.
		u := queue[head]
		head++

		result.Order = append(result.Order, u)

		for node := g.heads[u]; node != nil; node = node.next {
			v := node.vertex
			if !visited[v] {
				visited[v] = true
				queue = append(queue, v)
				result.TreeEdges = append(
					result.TreeEdges,
					Edge{From: u, To: v},
				)
			}
		}
	}

	return result, nil
}
