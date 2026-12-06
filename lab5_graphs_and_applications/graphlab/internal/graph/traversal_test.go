package graph

import (
	"fmt"
	"reflect"
	"testing"
)

func TestTraversals(t *testing.T) {
	tests := []struct {
		name     string
		count    int
		directed bool
		edges    []Edge
		start    int
		dfs      TraversalResult
		bfs      TraversalResult
	}{
		{
			name: "single vertex", count: 1, start: 1,
			dfs: TraversalResult{Order: []int{1}},
			bfs: TraversalResult{Order: []int{1}},
		},
		{
			name: "undirected path from highest vertex", count: 4, start: 4,
			edges: []Edge{{2, 3}, {3, 4}, {1, 2}},
			dfs:   TraversalResult{[]int{4, 3, 2, 1}, []Edge{{4, 3}, {3, 2}, {2, 1}}},
			bfs:   TraversalResult{[]int{4, 3, 2, 1}, []Edge{{4, 3}, {3, 2}, {2, 1}}},
		},
		{
			name: "branching undirected cycle", count: 5, start: 1,
			edges: []Edge{{3, 4}, {2, 5}, {1, 3}, {2, 4}, {1, 2}},
			dfs:   TraversalResult{[]int{1, 2, 4, 3, 5}, []Edge{{1, 2}, {2, 4}, {4, 3}, {2, 5}}},
			bfs:   TraversalResult{[]int{1, 2, 3, 4, 5}, []Edge{{1, 2}, {1, 3}, {2, 4}, {2, 5}}},
		},
		{
			name: "directed diamond", count: 4, directed: true, start: 1,
			edges: []Edge{{3, 4}, {1, 3}, {2, 4}, {1, 2}},
			dfs:   TraversalResult{[]int{1, 2, 4, 3}, []Edge{{1, 2}, {2, 4}, {1, 3}}},
			bfs:   TraversalResult{[]int{1, 2, 3, 4}, []Edge{{1, 2}, {1, 3}, {2, 4}}},
		},
		{
			name: "directed cycle from vertex two", count: 3, directed: true, start: 2,
			edges: []Edge{{1, 2}, {2, 3}, {3, 1}},
			dfs:   TraversalResult{[]int{2, 3, 1}, []Edge{{2, 3}, {3, 1}}},
			bfs:   TraversalResult{[]int{2, 3, 1}, []Edge{{2, 3}, {3, 1}}},
		},
		{
			name: "directed sink has no outgoing list", count: 3, directed: true, start: 3,
			edges: []Edge{{1, 2}, {2, 3}},
			dfs:   TraversalResult{Order: []int{3}},
			bfs:   TraversalResult{Order: []int{3}},
		},
		{
			name: "unreachable directed vertices", count: 5, directed: true, start: 1,
			edges: []Edge{{1, 2}, {2, 3}, {4, 1}},
			dfs:   TraversalResult{[]int{1, 2, 3}, []Edge{{1, 2}, {2, 3}}},
			bfs:   TraversalResult{[]int{1, 2, 3}, []Edge{{1, 2}, {2, 3}}},
		},
		{
			name: "undirected reachable component only", count: 4, start: 3,
			edges: []Edge{{1, 2}, {3, 4}},
			dfs:   TraversalResult{[]int{3, 4}, []Edge{{3, 4}}},
			bfs:   TraversalResult{[]int{3, 4}, []Edge{{3, 4}}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := newTestGraph(t, tc.count, tc.directed, tc.edges)
			before := graphState(t, g)
			for _, algorithm := range []struct {
				name string
				run  func(int) (TraversalResult, error)
				want TraversalResult
			}{
				{"DFS", g.DFS, tc.dfs},
				{"BFS", g.BFS, tc.bfs},
				{"DFSIterative", g.DFSIterative, tc.dfs},
			} {
				t.Run(algorithm.name, func(t *testing.T) {
					// Run twice to catch visited state accidentally retained between calls.
					for attempt := 0; attempt < 2; attempt++ {
						got, err := algorithm.run(tc.start)
						if err != nil {
							t.Fatal(err)
						}
						assertTraversal(t, got, algorithm.want)
					}
					if g.EdgeCount() != len(tc.edges) || !reflect.DeepEqual(graphState(t, g), before) {
						t.Fatal("traversal changed the graph")
					}
				})
			}
		})
	}
}

func TestTraversalsRejectInvalidStart(t *testing.T) {
	g := newTestGraph(t, 3, false, []Edge{{1, 2}, {2, 3}})
	for _, algorithm := range traversalAlgorithms(g) {
		for _, start := range []int{-1, 0, 4} {
			t.Run(fmt.Sprintf("%s/start=%d", algorithm.name, start), func(t *testing.T) {
				result, err := algorithm.run(start)
				if err == nil {
					t.Fatalf("invalid start %d accepted", start)
				}
				if len(result.Order) != 0 || len(result.TreeEdges) != 0 {
					t.Errorf("invalid start produced partial traversal: %+v", result)
				}
			})
		}
	}
}

func TestTraversalsMaximumSize(t *testing.T) {
	// A path exercises deep DFS stacks; a complete graph exercises many
	// already-visited neighbors and verifies that tree edges are not duplicated.
	for _, shape := range []string{"path", "complete"} {
		for _, directed := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/directed=%t", shape, directed), func(t *testing.T) {
				var edges []Edge
				for from := MaxVertices; from >= 1; from-- {
					for to := MaxVertices; to >= 1; to-- {
						if shape == "path" && to == from+1 || shape == "complete" && from != to && (directed || from < to) {
							edges = append(edges, Edge{From: from, To: to})
						}
					}
				}
				g := newTestGraph(t, MaxVertices, directed, edges)
				var order []int
				var pathEdges, starEdges []Edge
				for vertex := 1; vertex <= MaxVertices; vertex++ {
					order = append(order, vertex)
					if vertex > 1 {
						pathEdges = append(pathEdges, Edge{vertex - 1, vertex})
						starEdges = append(starEdges, Edge{1, vertex})
					}
				}
				for _, algorithm := range traversalAlgorithms(g) {
					t.Run(algorithm.name, func(t *testing.T) {
						wantEdges := pathEdges
						if shape == "complete" && algorithm.name == "BFS" {
							wantEdges = starEdges
						}
						result, err := algorithm.run(1)
						if err != nil {
							t.Fatal(err)
						}
						assertTraversal(t, result, TraversalResult{Order: order, TreeEdges: wantEdges})
					})
				}
			})
		}
	}
}

type testTraversalAlgorithm struct {
	name string
	run  func(int) (TraversalResult, error)
}

func traversalAlgorithms(g *Graph) []testTraversalAlgorithm {
	return []testTraversalAlgorithm{
		{"DFS", g.DFS},
		{"BFS", g.BFS},
		{"DFSIterative", g.DFSIterative},
	}
}

func assertTraversal(t *testing.T, got, want TraversalResult) {
	t.Helper()
	assertVertices(t, got.Order, want.Order)
	if len(got.TreeEdges) != len(want.TreeEdges) {
		t.Fatalf("tree edges = %v; want %v", got.TreeEdges, want.TreeEdges)
	}
	for i := range want.TreeEdges {
		if got.TreeEdges[i] != want.TreeEdges[i] {
			t.Fatalf("tree edges = %v; want %v (including parent-to-child direction)", got.TreeEdges, want.TreeEdges)
		}
	}
}
