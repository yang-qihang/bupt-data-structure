package bst

import (
	"fmt"
	"strings"
)

type Traversals struct{ Preorder, Inorder, Postorder []int }

func (t *Tree) Traverse() Traversals {
	result := Traversals{}
	var visit func(*node)
	visit = func(p *node) {
		if p == nil {
			return
		}
		result.Preorder = append(result.Preorder, p.key)
		visit(p.left)
		result.Inorder = append(result.Inorder, p.key)
		visit(p.right)
		result.Postorder = append(result.Postorder, p.key)
	}
	visit(t.root)
	return result
}

// Format prints right-root-left, so the root is on the left of the picture.
func (t *Tree) Format() string {
	if t.root == nil {
		return "(empty tree)\n"
	}
	var out strings.Builder
	var visit func(*node, int, string)
	visit = func(p *node, depth int, relation string) {
		if p == nil {
			return
		}
		visit(p.right, depth+1, "R")
		fmt.Fprintf(&out, "%s%s: %d\n", strings.Repeat("    ", depth), relation, p.key)
		visit(p.left, depth+1, "L")
	}
	visit(t.root, 0, "ROOT")
	return out.String()
}
