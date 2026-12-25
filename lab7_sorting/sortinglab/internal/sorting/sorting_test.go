package sorting

import (
	"slices"
	"testing"
)

var testCases = []struct {
	name string
	data []int
}{
	{"empty", []int{}},
	{"singleton", []int{1}},
	{"already sorted", []int{1, 2, 3, 4, 5}},
	{"reverse sorted", []int{5, 4, 3, 2, 1}},
	{"duplicates", []int{3, 1, 2, 3, 1}},
	{"all equal", []int{2, 2, 2, 2}},
	{"negative numbers", []int{-3, 5, -1, 0, 2}},
	{"mixed", []int{8, 3, 7, 1, 9, 4, 2, 6, 5}},
}

func TestSorting(t *testing.T) {
	less := func(a, b int) bool {
		return a < b
	}

	for _, algorithm := range Algorithms[int]() {
		t.Run(algorithm.Name, func(t *testing.T) {
			for _, tc := range testCases {
				t.Run(tc.name, func(t *testing.T) {
					data := slices.Clone(tc.data)

					// Use the standard library as a reference.
					want := slices.Clone(tc.data)
					slices.Sort(want)

					algorithm.Sort(data, less)

					if !slices.Equal(data, want) {
						t.Errorf("expected %v, got %v", want, data)
					}
				})
			}
		})
	}
}

func TestMetrics(t *testing.T) {
	// Independently verify the comparison counter
	// for every sorting algorithm.
	for _, algorithm := range Algorithms[int]() {
		t.Run(algorithm.Name, func(t *testing.T) {
			for _, tc := range testCases {
				t.Run(tc.name, func(t *testing.T) {
					data := slices.Clone(tc.data)

					var comparisons int64

					// Instrument the comparator to independently
					// count the actual number of key comparisons.
					less := func(a, b int) bool {
						comparisons++
						return a < b
					}

					metrics := algorithm.Sort(data, less)

					if metrics.Comparisons != comparisons {
						t.Errorf(
							"expected %d comparisons, got %d",
							comparisons,
							metrics.Comparisons,
						)
					}

					if metrics.Moves < 0 {
						t.Errorf(
							"negative movement count: %d",
							metrics.Moves,
						)
					}
				})
			}
		})
	}

	// Verify exact movement counts on small inputs
	// according to our implementations.
	movementTests := []struct {
		name string
		sort SortFunc[int]
		data []int
		want int64
	}{
		{"insertion/sorted", InsertionSort[int], []int{1, 2}, 0},
		{"insertion/reversed", InsertionSort[int], []int{2, 1}, 3},
		{"shell/reversed", ShellSort[int], []int{2, 1}, 3},
		{"bubble/reversed", BubbleSort[int], []int{2, 1}, 3},
		{"merge/sorted", MergeSort[int], []int{1, 2}, 4},
		{"merge/reversed", MergeSort[int], []int{2, 1}, 4},
		{"heap/sorted", HeapSort[int], []int{1, 2}, 8},
		{"heap/reversed", HeapSort[int], []int{2, 1}, 7},
	}

	for _, tt := range movementTests {
		t.Run(tt.name, func(t *testing.T) {
			data := slices.Clone(tt.data)

			metrics := tt.sort(data, func(a, b int) bool {
				return a < b
			})

			if metrics.Moves != tt.want {
				t.Errorf(
					"expected %d moves, got %d",
					tt.want,
					metrics.Moves,
				)
			}
		})
	}
}
