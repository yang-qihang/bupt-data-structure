package graph

import (
	"fmt"
)

const MaxVertices = 30

// Each adjNode is one node in a linked adjacency list.
type adjNode struct {
	vertex int
	next   *adjNode
}

// Graph stores vertices numbered from 1 to vertexCount.
// heads[0] is intentionally unused.
type Graph struct {
	vertexCount int
	edgeCount   int
	directed    bool
	heads       []*adjNode
}

type Edge struct {
	From int
	To   int
}

// Traversal algorithms will use this type later.
type TraversalResult struct {
	Order     []int
	TreeEdges []Edge
}

// NewGraph creates a graph with vertices but no edges.
func NewGraph(vertexCount int, directed bool) (*Graph, error) {
	if vertexCount < 1 || vertexCount > MaxVertices {
		return nil, fmt.Errorf("vertex count must be between 1 and %d", MaxVertices)
	}
	graph := &Graph{
		vertexCount: vertexCount,
		edgeCount:   0,
		directed:    directed,
		heads:       make([]*adjNode, vertexCount+1),
	}
	return graph, nil
}

func (g *Graph) VertexCount() int {
	return g.vertexCount
}

func (g *Graph) EdgeCount() int {
	return g.edgeCount
}

func (g *Graph) IsDirected() bool {
	return g.directed
}

func (g *Graph) AddEdge(from, to int) error {
	if err := g.validateVertex(from); err != nil {
		return err
	}

	if err := g.validateVertex(to); err != nil {
		return err
	}

	if from == to {
		return fmt.Errorf("self-loop at vertex %d is not allowed", from)
	}

	if g.hasNeighbor(from, to) {
		return fmt.Errorf("edge from %d to %d already exists", from, to)
	}

	g.insertNeighbor(from, to)

	if !g.directed {
		g.insertNeighbor(to, from)
	}

	g.edgeCount++
	return nil
}

func (g *Graph) Neighbors(vertex int) ([]int, error) {
	if err := g.validateVertex(vertex); err != nil {
		return nil, err
	}

	neighbors := make([]int, 0)

	for current := g.heads[vertex]; current != nil; current = current.next {
		neighbors = append(neighbors, current.vertex)
	}

	return neighbors, nil
}

// Internal Helpers:
func (g *Graph) validateVertex(vertex int) error {
	if vertex < 1 || vertex > g.vertexCount {
		return fmt.Errorf(
			"vertex %d is outside the valid range 1 to %d",
			vertex,
			g.vertexCount,
		)
	}

	return nil
}

func (g *Graph) hasNeighbor(from, to int) bool {
	for current := g.heads[from]; current != nil; current = current.next {
		if current.vertex == to {
			return true
		}
	}

	return false
}

// insertNeighbor assumes valid vertices and no duplicate entry.
// It keeps the linked list sorted in ascending order.
func (g *Graph) insertNeighbor(from, to int) {
	newNode := &adjNode{
		vertex: to,
	}

	head := g.heads[from]

	// Insert at the beginning if the list is empty or
	// the new neighbor belongs before the current head.

	if head == nil || to < head.vertex {
		newNode.next = head
		g.heads[from] = newNode
		return
	}

	// Find the node immediately before the insertion position
	current := head

	for current.next != nil && current.next.vertex < to {
		current = current.next
	}

	// Insert between current and current.next.
	newNode.next = current.next
	current.next = newNode
}
