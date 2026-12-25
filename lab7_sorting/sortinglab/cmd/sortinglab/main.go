package main

import (
	"fmt"
	"os"

	"github.com/yang-qihang/bupt-data-structure/lab7_sorting/sortinglab/internal/cli"
)

func main() {
	if err := cli.Run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
