package bst

import (
	"math/rand"
	"reflect"
	"slices"
	"testing"
)

func exampleTree() *Tree {
	tree := &Tree{}
	for _, key := range []int{50, 30, 70, 20, 40, 60, 80, 65} {
		tree.Insert(key)
	}
	return tree
}

func TestSearchLengths(t *testing.T) {
	tree := exampleTree()
	for _, tc := range []struct {
		key   int
		found bool
		path  []int
	}{
		{50, true, []int{50}}, {65, true, []int{50, 70, 60, 65}},
		{55, false, []int{50, 70, 60}}, {10, false, []int{50, 30, 20}},
	} {
		r := tree.Search(tc.key)
		if r.Found != tc.found || !reflect.DeepEqual(r.Path, tc.path) || r.Length() != len(tc.path) {
			t.Fatalf("key %d: %+v", tc.key, r)
		}
	}
	if r := (&Tree{}).Search(1); r.Found || r.Length() != 0 {
		t.Fatal(r)
	}
}

func TestTraversals(t *testing.T) {
	got := exampleTree().Traverse()
	want := Traversals{
		Preorder:  []int{50, 30, 20, 40, 70, 60, 65, 80},
		Inorder:   []int{20, 30, 40, 50, 60, 65, 70, 80},
		Postorder: []int{20, 40, 30, 65, 60, 80, 70, 50},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
	if got := (&Tree{}).Format(); got != "(empty tree)\n" {
		t.Fatal(got)
	}
}

func TestDeleteCases(t *testing.T) {
	for _, tc := range []struct {
		name   string
		keys   []int
		remove int
		want   []int
	}{
		{"leaf", []int{2, 1, 3}, 1, []int{2, 3}},
		{"only left child", []int{3, 2, 1}, 2, []int{1, 3}},
		{"only right child", []int{1, 2, 3}, 2, []int{1, 3}},
		{"root with one child", []int{1, 2}, 1, []int{2}},
		{"immediate successor", []int{2, 1, 3, 4}, 2, []int{1, 3, 4}},
		{"successor with right child", []int{50, 30, 70, 60, 65, 80}, 50, []int{30, 60, 65, 70, 80}},
		{"last root", []int{1}, 1, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree := &Tree{}
			for _, key := range tc.keys {
				tree.Insert(key)
			}
			if !tree.Delete(tc.remove) || tree.Size() != len(tc.want) || !reflect.DeepEqual(tree.Traverse().Inorder, tc.want) {
				t.Fatalf("size=%d, inorder=%v", tree.Size(), tree.Traverse().Inorder)
			}
			if tree.Delete(tc.remove) {
				t.Fatal("deleted an absent key")
			}
		})
	}
}

func TestRandomUpdatesPreserveOrdering(t *testing.T) {
	rng := rand.New(rand.NewSource(6))
	tree := &Tree{}
	reference := map[int]bool{}
	for i := 0; i < 1000; i++ {
		key := rng.Intn(101) - 50
		if rng.Intn(2) == 0 {
			if got := tree.Insert(key); got == reference[key] {
				t.Fatalf("insert %d", key)
			}
			reference[key] = true
		} else {
			if got := tree.Delete(key); got != reference[key] {
				t.Fatalf("delete %d", key)
			}
			delete(reference, key)
		}
		var expected []int
		for k := range reference {
			expected = append(expected, k)
		}
		slices.Sort(expected)
		if !slices.Equal(tree.Traverse().Inorder, expected) || tree.Size() != len(reference) {
			t.Fatalf("update %d: ordering or size", i)
		}
		for k := -50; k <= 50; k++ {
			if tree.Search(k).Found != reference[k] {
				t.Fatalf("update %d: search %d", i, k)
			}
		}
	}
}

func TestDuplicateAndExtremeKeys(t *testing.T) {
	tree := &Tree{}
	largest := int(^uint(0) >> 1)
	smallest := -largest - 1
	for _, key := range []int{0, smallest, largest} {
		if !tree.Insert(key) {
			t.Fatal(key)
		}
	}
	if tree.Insert(0) || tree.Size() != 3 {
		t.Fatal("duplicate changed tree")
	}
	if !tree.Delete(smallest) || !tree.Search(largest).Found {
		t.Fatal("extreme keys")
	}
}
