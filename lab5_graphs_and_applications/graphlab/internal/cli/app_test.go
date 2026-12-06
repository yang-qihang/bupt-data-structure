package cli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestInteractivePageNavigation(t *testing.T) {
	var out bytes.Buffer
	// Each operation ends with an extra Enter to return to the menu.
	input := "1\n1\n3\n1 2\n2 3\ndone\n\n2\n\n3\n1\n\n4\n1\n\n5\n1\n\n0\n"
	app := New(strings.NewReader(input), &out)
	app.clearScreen = func() error {
		fmt.Fprint(&out, "<clear>")
		return nil
	}
	if err := app.Run(); err != nil {
		t.Fatal(err)
	}

	pages := strings.Split(out.String(), "<clear>")
	// Six menu pages alternate with five operation pages.
	wantTitles := []string{
		"Graph Traversal Lab", "Create or replace graph",
		"Graph Traversal Lab", "Adjacency lists",
		"Graph Traversal Lab", "Recursive DFS",
		"Graph Traversal Lab", "BFS",
		"Graph Traversal Lab", "Nonrecursive DFS",
		"Graph Traversal Lab",
	}
	if len(pages) != len(wantTitles)+1 {
		t.Fatalf("got %d screen clears; want %d: %s", len(pages)-1, len(wantTitles), out.String())
	}
	for i, title := range wantTitles {
		page := pages[i+1]
		if !strings.HasPrefix(page, title+"\n") {
			t.Errorf("page %d does not start with %q: %s", i+1, title, page)
		}
		if i%2 == 1 && !strings.HasSuffix(page, "Press Enter to return to the menu...") {
			t.Errorf("operation page %d did not wait before clearing: %s", i+1, page)
		}
	}
	for _, want := range []string{"Graph created successfully.", "Visit order: 1 2 3", "Goodbye!"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestInteractiveErrorRemainsVisible(t *testing.T) {
	var out bytes.Buffer
	app := New(strings.NewReader("2\n\n0\n"), &out)
	app.clearScreen = func() error {
		fmt.Fprint(&out, "<clear>")
		return nil
	}
	if err := app.Run(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Error: create a graph first\n\nPress Enter to return to the menu...<clear>Graph Traversal Lab") {
		t.Fatalf("error was not kept visible until returning to menu: %s", out.String())
	}
}

func TestInteractiveEOFAtPause(t *testing.T) {
	var out bytes.Buffer
	app := New(strings.NewReader("2\n"), &out)
	clears := 0
	app.clearScreen = func() error {
		clears++
		return nil
	}
	if err := app.Run(); err != nil {
		t.Fatal(err)
	}
	if clears != 2 {
		t.Fatalf("got %d clears; EOF at pause should leave the operation page visible", clears)
	}
}

func TestRunReportsScreenClearFailure(t *testing.T) {
	for _, failAt := range []int{1, 2} {
		t.Run(fmt.Sprintf("clear=%d", failAt), func(t *testing.T) {
			var out bytes.Buffer
			app := New(strings.NewReader("2\n"), &out)
			want := errors.New("terminal unavailable")
			clears := 0
			app.clearScreen = func() error {
				clears++
				if clears == failAt {
					return want
				}
				return nil
			}
			if err := app.Run(); !errors.Is(err, want) {
				t.Fatalf("Run() error = %v; want %v", err, want)
			}
		})
	}
}

func TestRedirectedStreamsDisableScreenNavigation(t *testing.T) {
	var out bytes.Buffer
	app := New(strings.NewReader("2\n0\n"), &out)
	if app.clearScreen != nil {
		t.Fatal("screen clearing enabled for redirected streams")
	}
	if err := app.Run(); err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(out.String(), "\x1b") || strings.Contains(out.String(), "Press Enter") {
		t.Fatalf("redirected output contains screen controls or pauses: %q", out.String())
	}
	if !strings.Contains(out.String(), "Goodbye!") {
		t.Fatal("redirected input was consumed by an interactive pause")
	}

	// Pipes are *os.File values too, but must not be mistaken for terminals.
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { reader.Close(); writer.Close() })
	if newScreenClearer(reader, writer) != nil {
		t.Fatal("screen clearing enabled for pipes")
	}
}
