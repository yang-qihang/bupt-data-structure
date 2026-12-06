package cli

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/yang-qihang/bupt-data-structure/lab5_graphs_and_applications/graphlab/internal/graph"
)

func TestReadEdge(t *testing.T) {
	tests := []struct {
		name  string
		input string
		edge  graph.Edge
		done  bool
		eof   bool
	}{
		{name: "edge", input: "1 2\n", edge: graph.Edge{From: 1, To: 2}},
		{name: "whitespace", input: "  1\t2  \r\n", edge: graph.Edge{From: 1, To: 2}},
		{name: "done", input: "done\n", done: true},
		{name: "case insensitive done without newline", input: " DoNe ", done: true},
		{name: "blank line", input: "\n", done: true},
		{name: "whitespace line", input: " \t\r\n", done: true},
		{name: "retry invalid edges", input: "1\na b\n0 2\n1 4\n1 2 3\n2 3\n", edge: graph.Edge{From: 2, To: 3}},
		{name: "finish after invalid input", input: "bad\ndone\n", done: true},
		{name: "EOF is not done", eof: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			app := New(strings.NewReader(tc.input), &out)
			edge, done, err := app.readEdge("Edge: ", 3)
			if tc.eof {
				if !errors.Is(err, io.EOF) || done {
					t.Fatalf("got edge=%v, done=%t, err=%v; want EOF without completion", edge, done, err)
				}
				return
			}
			if err != nil || edge != tc.edge || done != tc.done {
				t.Fatalf("got (%v, %t, %v); want (%v, %t, nil)", edge, done, err, tc.edge, tc.done)
			}
		})
	}
}

func TestReadGraphVariableEdgeCount(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		directed  bool
		neighbors [][]int
		edges     int
	}{
		{
			name: "single vertex with blank finish", input: "1\n1\n\n",
			neighbors: [][]int{{}},
		},
		{
			name: "directed graph with no edges", input: "2\n3\ndone\n", directed: true,
			neighbors: [][]int{{}, {}, {}},
		},
		{
			name: "undirected graph", input: "1\n3\n1 2\n2 3\ndone\n", edges: 2,
			neighbors: [][]int{{2}, {1, 3}, {2}},
		},
		{
			name: "complete graph still accepts done", input: "2\n2\n1 2\n2 1\ndone\n", directed: true, edges: 2,
			neighbors: [][]int{{2}, {1}},
		},
		{
			name: "retry self-loop and reversed duplicate", input: "1\n3\n1 1\n1 2\n2 1\n2 3\nDoNe", edges: 2,
			neighbors: [][]int{{2}, {1, 3}, {2}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			app := New(strings.NewReader(tc.input), &out)
			g, err := app.readGraph()
			if err != nil {
				t.Fatal(err)
			}
			if g.VertexCount() != len(tc.neighbors) || g.EdgeCount() != tc.edges || g.IsDirected() != tc.directed {
				t.Fatalf("unexpected graph properties: vertices=%d, edges=%d, directed=%t", g.VertexCount(), g.EdgeCount(), g.IsDirected())
			}
			for i, want := range tc.neighbors {
				got, err := g.Neighbors(i + 1)
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Errorf("Neighbors(%d) = (%v, %v); want %v", i+1, got, err, want)
				}
			}
			if strings.Contains(out.String(), "Number of edges") {
				t.Fatal("still asks for an upfront edge count")
			}
		})
	}
}

func TestRunReturnsToMenuAfterEdges(t *testing.T) {
	for _, finish := range []string{"done", ""} {
		t.Run("finish="+finish, func(t *testing.T) {
			var out bytes.Buffer
			input := "1\n1\n3\n1 2\n2 3\n" + finish + "\n4\n1\n0\n"
			app := New(strings.NewReader(input), &out)
			if err := app.Run(); err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"Graph created successfully.", "BFS", "Visit order: 1 2 3", "Goodbye!"} {
				if !strings.Contains(out.String(), want) {
					t.Errorf("output missing %q: %s", want, out.String())
				}
			}
		})
	}
}

func TestRunPreservesGraphOnUnfinishedOrDisconnectedReplacement(t *testing.T) {
	for _, finish := range []string{"", "done\n0\n"} {
		t.Run("finish="+finish, func(t *testing.T) {
			var out bytes.Buffer
			app := New(strings.NewReader("1\n1\n3\n1 2\n"+finish), &out)
			original, err := graph.NewGraph(1, false)
			if err != nil {
				t.Fatal(err)
			}
			app.current = original
			if err := app.Run(); err != nil {
				t.Fatal(err)
			}
			if app.current != original {
				t.Fatal("unfinished or disconnected replacement overwrote the original graph")
			}
			if finish != "" && !strings.Contains(out.String(), "undirected graph must be connected") {
				t.Fatalf("disconnected graph was not reported: %s", out.String())
			}
		})
	}
}
