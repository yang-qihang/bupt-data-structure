package graph

import (
	"fmt"
	"reflect"
	"testing"
)

func TestNewGraph(t *testing.T) {
	for _, directed := range []bool{false, true} {
		for _, count := range []int{-1, 0, 1, MaxVertices, MaxVertices + 1} {
			t.Run(fmt.Sprintf("vertices=%d/directed=%t", count, directed), func(t *testing.T) {
				g, err := NewGraph(count, directed)
				if count < 1 || count > MaxVertices {
					if err == nil || g != nil {
						t.Fatalf("NewGraph(%d, %t) = (%v, %v); want nil graph and error", count, directed, g, err)
					}
					return
				}
				if err != nil || g == nil {
					t.Fatalf("NewGraph(%d, %t) = (%v, %v)", count, directed, g, err)
				}
				if g.VertexCount() != count || g.EdgeCount() != 0 || g.IsDirected() != directed {
					t.Fatalf("unexpected graph properties: vertices=%d, edges=%d, directed=%t", g.VertexCount(), g.EdgeCount(), g.IsDirected())
				}
				for vertex := 1; vertex <= count; vertex++ {
					neighbors, err := g.Neighbors(vertex)
					if err != nil || len(neighbors) != 0 {
						t.Errorf("Neighbors(%d) = (%v, %v); want empty list", vertex, neighbors, err)
					}
				}
			})
		}
	}
}

func TestAddEdge(t *testing.T) {
	tests := []struct {
		name     string
		directed bool
		edges    []Edge
		want     [][]int
	}{
		{
			name:  "undirected edges are mirrored and sorted",
			edges: []Edge{{1, 4}, {1, 2}, {1, 3}, {3, 4}},
			want:  [][]int{{2, 3, 4}, {1}, {1, 4}, {1, 3}},
		},
		{
			name:     "directed edges are not mirrored",
			directed: true,
			edges:    []Edge{{1, 4}, {1, 2}, {1, 3}, {3, 4}},
			want:     [][]int{{2, 3, 4}, {}, {4}, {}},
		},
		{
			name:     "opposite directed edges are distinct",
			directed: true,
			edges:    []Edge{{1, 2}, {2, 1}},
			want:     [][]int{{2}, {1}, {}, {}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := newTestGraph(t, 4, tc.directed, tc.edges)
			if g.EdgeCount() != len(tc.edges) {
				t.Errorf("EdgeCount() = %d; want %d logical edges", g.EdgeCount(), len(tc.edges))
			}
			if got := graphState(t, g); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("adjacency lists = %v; want %v", got, tc.want)
			}
		})
	}
}

func TestAddEdgeRejectsInvalidInputWithoutChangingGraph(t *testing.T) {
	for _, directed := range []bool{false, true} {
		tests := []struct {
			name string
			edge Edge
		}{
			{"negative source", Edge{-1, 2}},
			{"zero source", Edge{0, 2}},
			{"source too large", Edge{4, 2}},
			{"negative destination", Edge{1, -1}},
			{"zero destination", Edge{1, 0}},
			{"destination too large", Edge{1, 4}},
			{"self-loop", Edge{2, 2}},
			{"duplicate", Edge{1, 2}},
		}
		if !directed {
			tests = append(tests, struct {
				name string
				edge Edge
			}{"reversed duplicate", Edge{2, 1}})
		}
		for _, tc := range tests {
			t.Run(fmt.Sprintf("directed=%t/%s", directed, tc.name), func(t *testing.T) {
				g := newTestGraph(t, 3, directed, []Edge{{1, 2}})
				before := graphState(t, g)
				if err := g.AddEdge(tc.edge.From, tc.edge.To); err == nil {
					t.Fatalf("AddEdge(%d, %d) succeeded; want error", tc.edge.From, tc.edge.To)
				}
				if g.EdgeCount() != 1 || !reflect.DeepEqual(graphState(t, g), before) {
					t.Fatal("rejected edge changed the graph")
				}
			})
		}
	}
}

func TestNeighbors(t *testing.T) {
	g := newTestGraph(t, 3, false, []Edge{{1, 3}, {1, 2}})
	for _, vertex := range []int{-1, 0, 4} {
		if _, err := g.Neighbors(vertex); err == nil {
			t.Errorf("Neighbors(%d) succeeded; want error", vertex)
		}
	}

	neighbors, err := g.Neighbors(1)
	if err != nil {
		t.Fatal(err)
	}
	assertVertices(t, neighbors, []int{2, 3})
	neighbors[0] = 99
	again, err := g.Neighbors(1)
	if err != nil {
		t.Fatal(err)
	}
	assertVertices(t, again, []int{2, 3})
}

// These helpers are shared by both test files in package graph.
func newTestGraph(t *testing.T, count int, directed bool, edges []Edge) *Graph {
	t.Helper()
	g, err := NewGraph(count, directed)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range edges {
		if err := g.AddEdge(edge.From, edge.To); err != nil {
			t.Fatalf("AddEdge(%d, %d): %v", edge.From, edge.To, err)
		}
	}
	return g
}

func graphState(t *testing.T, g *Graph) [][]int {
	t.Helper()
	state := make([][]int, g.VertexCount())
	for vertex := 1; vertex <= g.VertexCount(); vertex++ {
		neighbors, err := g.Neighbors(vertex)
		if err != nil {
			t.Fatal(err)
		}
		state[vertex-1] = neighbors
	}
	return state
}

func assertVertices(t *testing.T, got, want []int) {
	t.Helper()
	// Treat nil and an allocated empty slice as the same empty sequence.
	if len(got) != len(want) {
		t.Fatalf("vertices = %v; want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("vertices = %v; want %v", got, want)
		}
	}
}
