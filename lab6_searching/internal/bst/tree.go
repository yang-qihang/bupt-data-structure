package bst

type node struct {
	key         int
	left, right *node
}

// Tree is an unbalanced BST with distinct integer keys. Its zero value is empty.
type Tree struct {
	root *node
	size int
}

type SearchResult struct {
	Found bool
	Path  []int
}

// Length counts examined keys; reaching a nil link does not compare a key.
func (r SearchResult) Length() int { return len(r.Path) }
func (t *Tree) Size() int          { return t.size }

func (t *Tree) Search(key int) SearchResult {
	result := SearchResult{}
	for p := t.root; p != nil; {
		result.Path = append(result.Path, p.key)
		switch {
		case key == p.key:
			result.Found = true
			return result
		case key < p.key:
			p = p.left
		default:
			p = p.right
		}
	}
	return result
}

// A link points to either the root field or one of a parent's child fields.
func (t *Tree) Insert(key int) bool {
	link := &t.root
	for *link != nil {
		switch {
		case key == (*link).key:
			return false
		case key < (*link).key:
			link = &(*link).left
		default:
			link = &(*link).right
		}
	}
	*link = &node{key: key}
	t.size++
	return true
}

func (t *Tree) Delete(key int) bool {
	link := &t.root
	for *link != nil && (*link).key != key {
		if key < (*link).key {
			link = &(*link).left
		} else {
			link = &(*link).right
		}
	}
	if *link == nil {
		return false
	}
	target := *link
	switch {
	case target.left == nil:
		*link = target.right
	case target.right == nil:
		*link = target.left
	default:
		// The smallest key in the right subtree is the inorder successor.
		successor := &target.right
		for (*successor).left != nil {
			successor = &(*successor).left
		}
		target.key = (*successor).key
		*successor = (*successor).right
	}
	t.size--
	return true
}
