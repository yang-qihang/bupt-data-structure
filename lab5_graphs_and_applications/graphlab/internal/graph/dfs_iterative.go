package graph

func (g *Graph) DFSIterative(start int) (TraversalResult, error) {
	if err := g.validateVertex(start); err != nil {
		return TraversalResult{}, err
	}

	fS := frameStack{}
	fS.push(dfsFrame{
		vertex: start,
		next:   g.heads[start],
	})

	// We need to use a boolean slice to remember the state of each vertex
	// Whether it has been visited
	visited := make([]bool, g.VertexCount()+1)
	visited[start] = true

	res := TraversalResult{
		Order: make([]int, 0, g.VertexCount()+1),
	}
	res.Order = append(res.Order, start)

	for fS.top != nil {
		// if the top node's frame's next field is null
		// then there's nothing left to do with this node
		if fS.top.frame.next == nil {
			fS.pop()
			continue
		}

		// Otherwise, we try to find a new vertex to visit
		// In fact this inner loop can be removed as well.
		// In that case,
		//
		// Each iteration of the outer for loop does exactly one of the following three:
		//    Pop an exhausted frame.
		//    Examine and skip an already visited neighbor.
		//    Discover a new vertex and push a frame.

		for fS.top.frame.next != nil {
			// we have to advance the pointer here, not in the header
			// or in the case visited[v] = false, we will miss that iteration!
			//
			// Pay attention to the order of the following two statements!
			current := fS.top.frame.next
			fS.top.frame.next = fS.top.frame.next.next

			v := current.vertex
			if !visited[v] {
				// update res
				res.Order = append(res.Order, v)
				res.TreeEdges = append(res.TreeEdges, Edge{From: fS.top.frame.vertex, To: v})
				// mark as visited
				visited[v] = true
				// push another node to the stack
				fS.push(dfsFrame{
					vertex: v,
					next:   g.heads[v],
				})
				break
			}
		}
	}

	return res, nil
}
