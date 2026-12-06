package main

import (
	"fmt"
	"os"

	"github.com/yang-qihang/bupt-data-structure/lab5_graphs_and_applications/graphlab/internal/cli"
)

func main() {
	app := cli.New(os.Stdin, os.Stdout)
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Graph lab:", err)
		os.Exit(1)
	}
}
