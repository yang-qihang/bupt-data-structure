package cli

import (
	"fmt"
	"strings"

	"github.com/yang-qihang/bupt-data-structure/lab6_search/searchlab/internal/bst"
)

func (a *App) treeOperation(choice int) error {
	if choice == 1 {
		return a.createTree()
	}
	if a.tree == nil {
		return fmt.Errorf("create a tree first")
	}
	switch choice {
	case 2:
		fmt.Fprint(a.out, a.tree.Format())
	case 3:
		result := a.tree.Traverse()
		fmt.Fprintf(a.out, "Preorder:  %v\nInorder:   %v\nPostorder: %v\n", result.Preorder, result.Inorder, result.Postorder)
	case 4, 5, 6:
		key, err := a.readKey("Integer key (or 'cancel'): ")
		if err != nil {
			return err
		}
		switch choice {
		case 4:
			result := a.tree.Search(key)
			fmt.Fprintf(a.out, "Found: %t\nPath: %v\nSearch length: %d\n", result.Found, result.Path, result.Length())
			fmt.Fprintln(a.out, "Length = examined keys; the final nil link is not counted.")
		case 5:
			if a.tree.Search(key).Found {
				fmt.Fprintln(a.out, "Duplicate key; tree unchanged.")
				return nil
			}
			if a.tree.Size() >= 100 {
				return fmt.Errorf("the interactive tree is limited to 100 keys")
			}
			a.tree.Insert(key)
			fmt.Fprintln(a.out, "Key inserted.")
			fmt.Fprint(a.out, a.tree.Format())
		case 6:
			if !a.tree.Delete(key) {
				fmt.Fprintln(a.out, "Key not found; tree unchanged.")
				return nil
			}
			fmt.Fprintln(a.out, "Key deleted.")
			fmt.Fprint(a.out, a.tree.Format())
		}
	}
	return nil
}

func (a *App) createTree() error {
	fmt.Fprintln(a.out, "Enter up to 100 integers separated by spaces. Blank = empty tree.")
	fmt.Fprintln(a.out, "Duplicates are ignored. Type 'cancel' to keep the existing tree.")
	for {
		line, err := a.readLine("Keys: ")
		if err != nil {
			return err
		}
		if strings.EqualFold(line, "cancel") {
			return errCancelled
		}
		keys, err := parseKeys(line)
		if err != nil {
			fmt.Fprintln(a.out, "Error:", err)
			continue
		}
		candidate := &bst.Tree{}
		for _, key := range keys {
			candidate.Insert(key)
		}
		a.tree = candidate
		fmt.Fprintf(a.out, "Tree created: %d keys; %d duplicate inputs ignored.\n", candidate.Size(), len(keys)-candidate.Size())
		fmt.Fprint(a.out, candidate.Format())
		return nil
	}
}
