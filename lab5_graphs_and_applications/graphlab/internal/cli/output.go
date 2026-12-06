package cli

import (
	"fmt"

	"github.com/yang-qihang/bupt-data-structure/lab5_graphs_and_applications/graphlab/internal/graph"
)

func (a *App) printMenu() {
	fmt.Fprintln(a.out, "\n1. Create or replace graph")
	fmt.Fprintln(a.out, "2. Display adjacency lists")
	fmt.Fprintln(a.out, "3. Recursive DFS")
	fmt.Fprintln(a.out, "4. BFS")
	fmt.Fprintln(a.out, "5. Nonrecursive DFS")
	fmt.Fprintln(a.out, "0. Exit")
}

func (a *App) printGraph(g *graph.Graph) {
	kind := "Undirected"
	if g.IsDirected() {
		kind = "Directed"
	}
	fmt.Fprintf(a.out, "%s graph: %d vertices, %d edges\n", kind, g.VertexCount(), g.EdgeCount())
	for vertex := 1; vertex <= g.VertexCount(); vertex++ {
		neighbors, err := g.Neighbors(vertex)
		if err != nil {
			a.printError(err)
			return
		}
		fmt.Fprintf(a.out, "%d:", vertex)
		for _, neighbor := range neighbors {
			fmt.Fprintf(a.out, " -> %d", neighbor)
		}
		fmt.Fprintln(a.out, " -> nil")
	}
}

func (a *App) printTraversal(
	name string,
	start int,
	result graph.TraversalResult,
) {
	fmt.Fprintf(a.out, "\n%s\nStarting vertex: %d\n", name, start)
	fmt.Fprint(a.out, "Visit order:")
	for _, vertex := range result.Order {
		fmt.Fprintf(a.out, " %d", vertex)
	}
	fmt.Fprintln(a.out)

	fmt.Fprint(a.out, "Tree edges: {")
	for i, edge := range result.TreeEdges {
		if i > 0 {
			fmt.Fprint(a.out, ", ")
		}
		fmt.Fprintf(a.out, "(%d -> %d)", edge.From, edge.To)
	}
	fmt.Fprintln(a.out, "}")
}

func (a *App) printError(err error) {
	fmt.Fprintf(a.out, "Error: %v\n", err)
}
