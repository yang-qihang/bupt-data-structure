// we have a few custom-built functions that are used to:
//  1. read a line
//  2. read an integer
//  3. read an edge
//  4. read a graph
package cli

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/yang-qihang/bupt-data-structure/lab5_graphs_and_applications/graphlab/internal/graph"
)

func (a *App) readLine(prompt string) (string, error) {
	fmt.Fprint(a.out, prompt)
	line, err := a.in.ReadString('\n')
	// A final line without a newline is still valid input.
	if err != nil && !(errors.Is(err, io.EOF) && len(line) > 0) {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func (a *App) readInt(
	prompt string,
	min int,
	max int,
) (int, error) {
	for {
		line, err := a.readLine(prompt)
		if err != nil {
			return 0, err
		}
		value, err := strconv.Atoi(line)
		if err != nil || value < min || value > max {
			fmt.Fprintf(a.out, "Enter one integer between %d and %d.\n", min, max)
			continue
		}
		return value, nil
	}
}

// readEdge returns done=true when the user enters "done" or a blank line.
func (a *App) readEdge(
	prompt string,
	vertexCount int,
) (graph.Edge, bool, error) {
	for {
		line, err := a.readLine(prompt)
		if err != nil {
			return graph.Edge{}, false, err
		}
		if line == "" || strings.EqualFold(line, "done") {
			return graph.Edge{}, true, nil
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			fmt.Fprintln(a.out, "Enter two vertex numbers, for example: 1 2; or type 'done' to finish.")
			continue
		}

		from, fromErr := strconv.Atoi(fields[0])
		to, toErr := strconv.Atoi(fields[1])
		if fromErr != nil || toErr != nil || from < 1 || from > vertexCount || to < 1 || to > vertexCount {
			fmt.Fprintf(a.out, "Both vertices must be integers between 1 and %d.\n", vertexCount)
			continue
		}
		return graph.Edge{From: from, To: to}, false, nil
	}
}

func (a *App) readGraph() (*graph.Graph, error) {
	fmt.Fprintln(a.out, "Graph type: 1. Undirected  2. Directed")
	graphType, err := a.readInt("Graph type (1-2): ", 1, 2)
	if err != nil {
		return nil, err
	}
	vertexCount, err := a.readInt("Number of vertices (1-30): ", 1, graph.MaxVertices)
	if err != nil {
		return nil, err
	}

	directed := graphType == 2
	candidate, err := graph.NewGraph(vertexCount, directed)
	if err != nil {
		return nil, err
	}

	fmt.Fprintln(a.out, "Enter each edge as: from to. Type 'done' or press Enter on a blank line to finish.")
	fmt.Fprintln(a.out, "Self-loops and duplicate edges are not allowed.")
	for {
		edge, done, err := a.readEdge(fmt.Sprintf("Edge %d (or 'done'): ", candidate.EdgeCount()+1), vertexCount)
		if err != nil {
			return nil, err
		}
		if done {
			return candidate, nil
		}
		if err := candidate.AddEdge(edge.From, edge.To); err != nil {
			a.printError(err)
		}
	}
}
