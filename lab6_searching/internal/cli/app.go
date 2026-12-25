package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"

	"github.com/yang-qihang/bupt-data-structure/lab6_search/searchlab/internal/bst"
	"github.com/yang-qihang/bupt-data-structure/lab6_search/searchlab/internal/hashtable"
)

type page int

const (
	homePage page = iota
	treePage
	hashPage
)

type App struct {
	in          *bufio.Reader
	out         io.Writer
	tree        *bst.Tree
	table       *hashtable.Table
	page        page
	clearScreen func() error
}

func New(in io.Reader, out io.Writer) *App {
	return &App{in: bufio.NewReader(in), out: out, clearScreen: newScreenClearer(in, out)}
}

// Navigation changes one state; operations return to the current submenu.
func (a *App) Run() error {
	for {
		if err := a.startPage(a.title()); err != nil {
			return err
		}
		maxChoice := a.printMenu()
		choice, err := a.readInt("Choose an operation: ", 0, maxChoice)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if choice == 0 {
			if a.page == homePage {
				fmt.Fprintln(a.out, "Goodbye!")
				return nil
			}
			a.page = homePage
			continue
		}
		if a.page == homePage {
			a.page = page(choice)
			continue
		}
		if err = a.startPage(a.operationTitle(choice)); err != nil {
			return err
		}
		if a.page == treePage {
			err = a.treeOperation(choice)
		} else {
			err = a.hashOperation(choice)
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			fmt.Fprintln(a.out, "Error:", err)
		}
		if a.clearScreen != nil {
			if _, err = a.readLine("\nPress Enter to return to the menu..."); errors.Is(err, io.EOF) {
				return nil
			} else if err != nil {
				return err
			}
		}
	}
}

func (a *App) title() string {
	switch a.page {
	case treePage:
		return "Binary Search Tree"
	case hashPage:
		return "Pinyin Hash Table"
	default:
		return "Search Lab"
	}
}

func (a *App) printMenu() int {
	switch a.page {
	case treePage:
		if a.tree == nil {
			fmt.Fprintln(a.out, "Current tree: not created")
		} else {
			fmt.Fprintf(a.out, "Current tree: %d keys\n", a.tree.Size())
		}
		fmt.Fprintln(a.out, "\n1. Create or replace tree\n2. Print tree\n3. Traversals\n4. Search and search length\n5. Insert key\n6. Delete key\n0. Back")
		return 6
	case hashPage:
		if a.table == nil {
			fmt.Fprintln(a.out, "Current table: not created")
		} else {
			fmt.Fprintf(a.out, "Current table: %d names, m=%d, %s\n", len(a.table.Records()), a.table.Capacity(), a.table.Method())
		}
		fmt.Fprintln(a.out, "\n1. Build from 30 scientists\n2. Build from 30 custom names\n3. Print table and statistics\n4. Search by pinyin\n5. Compare hash functions\n6. Compare collision methods\n7. Find a collision-free modulus\n8. List names and pinyin\n0. Back")
		return 8
	default:
		fmt.Fprintln(a.out, "\n1. Binary search tree\n2. Pinyin hash table\n0. Exit")
		return 2
	}
}

func (a *App) operationTitle(choice int) string {
	if a.page == treePage {
		return [...]string{"", "Create or replace tree", "Tree structure (right-root-left)", "Tree traversals", "BST search", "Insert key", "Delete key"}[choice]
	}
	return [...]string{"", "Build scientist table", "Build custom table", "Hash table and statistics", "Pinyin search", "Hash function comparison", "Collision method comparison", "Collision-free modulus", "Names and pinyin"}[choice]
}
