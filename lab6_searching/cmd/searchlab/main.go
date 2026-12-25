package main

import (
	"fmt"
	"github.com/yang-qihang/bupt-data-structure/lab6_search/searchlab/internal/cli"
	"os"
)

func main() {
	if err := cli.New(os.Stdin, os.Stdout).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
