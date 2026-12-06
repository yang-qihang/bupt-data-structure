package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"

	"github.com/yang-qihang/bupt-data-structure/lab5_graphs_and_applications/graphlab/internal/graph"
)

type App struct {
	in      *bufio.Reader
	out     io.Writer
	current *graph.Graph
	// Nil for redirected streams; otherwise clears the interactive terminal.
	clearScreen func() error
}

// create a new app
func New(in io.Reader, out io.Writer) *App {
	return &App{
		in:          bufio.NewReader(in),
		out:         out,
		clearScreen: newScreenClearer(in, out),
	}
}

// the entry point of the logic
func (a *App) Run() error {
	pageTitles := [...]string{
		"", "Create or replace graph", "Adjacency lists",
		"Recursive DFS", "BFS", "Nonrecursive DFS",
	}
	for {
		if err := a.startPage("Graph Traversal Lab"); err != nil {
			return err
		}
		a.printMenu()
		choice, err := a.readInt("Choose an operation (0-5): ", 0, 5)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if choice != 0 {
			if err := a.startPage(pageTitles[choice]); err != nil {
				return err
			}
		}

		switch choice {
		case 0:
			fmt.Fprintln(a.out, "Goodbye!")
			return nil
		case 1:
			err = a.createGraph()
		case 2:
			if a.current == nil {
				err = fmt.Errorf("create a graph first")
			} else {
				a.printGraph(a.current)
			}
		case 3, 4, 5:
			err = a.runTraversal(choice)
		}

		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			a.printError(err)
		}
		// Keep results and errors visible until the user chooses to return.
		// Scripts and tests do not need to supply extra blank lines.
		if a.clearScreen != nil {
			_, err := a.readLine("\nPress Enter to return to the menu...")
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return err
			}
		}
	}
}

func (a *App) createGraph() error {
	candidate, err := a.readGraph()
	if err != nil {
		return err
	}

	// The required undirected-graph exercise accepts connected graphs only.
	if !candidate.IsDirected() {
		result, err := candidate.DFS(1)
		if err != nil {
			return err
		}
		if len(result.Order) != candidate.VertexCount() {
			return fmt.Errorf("undirected graph must be connected; the new graph was not saved")
		}
	}

	// Preserve the existing graph until the replacement is fully validated.
	a.current = candidate
	fmt.Fprintln(a.out, "Graph created successfully.")
	a.printGraph(a.current)
	return nil
}

func (a *App) runTraversal(choice int) error {
	if a.current == nil {
		return fmt.Errorf("create a graph first")
	}

	start, err := a.readInt("Starting vertex: ", 1, a.current.VertexCount())
	if err != nil {
		return err
	}

	var name string
	var result graph.TraversalResult
	switch choice {
	case 3:
		name = "Recursive DFS"
		result, err = a.current.DFS(start)
	case 4:
		name = "BFS"
		result, err = a.current.BFS(start)
	case 5:
		name = "Nonrecursive DFS"
		result, err = a.current.DFSIterative(start)
	default:
		return fmt.Errorf("unknown traversal operation: %d", choice)
	}
	if err != nil {
		return err
	}

	a.printTraversal(name, start, result)
	if len(result.Order) < a.current.VertexCount() {
		fmt.Fprintf(a.out, "Reached %d of %d vertices from %d.\n",
			len(result.Order), a.current.VertexCount(), start)
	}
	return nil
}
