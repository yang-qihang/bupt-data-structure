# About this module

This module is the implementation of the 5th lab on **graphs and their applications** in BUPT's 2nd year's Data Structure course for Software Engineering students.

The implementation uses Go and stores each vertex's neighbors in an actual linked list.

## Run

From this directory, run:

```sh
go run ./cmd/graphlab
```

To build a standalone executable:

```sh
go build -o graphlab ./cmd/graphlab
./graphlab
```

The Go version required by this project is specified in `go.mod`.

## Menu and input

- `1`: create or replace a graph; select `1` for undirected or `2` for directed.
- `2`: display the adjacency lists.
- `3`: recursive DFS.
- `4`: BFS.
- `5`: nonrecursive DFS using the custom linked stack.
- `0`: exit. End-of-file also exits cleanly.

In an interactive terminal, switching between the menu and an operation clears the screen.
Results and errors stay visible until you press Enter to return to the menu.
Linux clears both the visible page and saved scrollback using terminal escape sequences
(`ESC[2J` and `ESC[3J`), then moves the cursor home. Windows uses the built-in `cls` command.
Terminal detection uses `golang.org/x/term`. Redirected input/output and Linux terminals with
`TERM=dumb` keep continuous output and do not require extra Enter presses.

Enter each answer on its own line. An edge is two vertex numbers separated by a space, such as `1 2`.
There is no upfront edge count: enter as many edges as you need, then type `done` (case-insensitive)
or press Enter on a blank line to finish. Finish immediately to create a graph with no edges.
Vertices are numbered from 1 to n, with 1 to 30 vertices allowed. Duplicate edges and self-loops are rejected.
Invalid input is retried. Neighbor lists are sorted in ascending order, so input order does not affect traversal order.

Undirected graphs must be connected. A rejected or unfinished replacement leaves the current graph intact.
Directed graphs may have unreachable vertices; traversal visits only vertices reachable from the selected start.
Both DFS versions produce the same visit sequence and tree edges. Tree edges are always printed as parent-to-child
arrows, including for undirected input. A single vertex has an empty tree-edge set.

For example, create an undirected graph with four vertices and enter edges `1 2`, `1 3`, and `2 4`, followed by `done`.
Starting at 1, DFS visits `1 2 4 3`, while BFS visits `1 2 3 4`.

## Tests

```sh
go test ./...
```

`internal/graph/graph_test.go` checks graph construction, adjacency ordering, edge validation, and neighbor copies.
`internal/graph/traversal_test.go` checks visit sequences, directed tree edges, invalid starts, repeated traversals,
and boundary cases, including single vertices and graphs with 30 vertices.
`internal/cli/input_test.go` checks finishing edge entry, input retries, and returning to the menu.
`internal/cli/app_test.go` checks page switching, result/error pauses, EOF, and redirected streams.
