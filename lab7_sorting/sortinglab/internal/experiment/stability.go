package experiment

import (
	"slices"

	"github.com/yang-qihang/bupt-data-structure/lab7_sorting/sortinglab/internal/sorting"
)

type record struct {
	key           int
	originalIndex int
}

type StabilityResult struct {
	Algorithm     string
	Valid         bool
	StableOnInput bool
}

func CheckStability(keys []int) []StabilityResult {
	original := make([]record, len(keys))

	for i, key := range keys {
		original[i] = record{
			key:           key,
			originalIndex: i,
		}
	}

	algorithms := sorting.Algorithms[record]()
	results := make([]StabilityResult, 0, len(algorithms))

	less := func(a, b record) bool {
		return a.key < b.key
	}

	for _, algorithm := range algorithms {
		data := slices.Clone(original)

		algorithm.Sort(data, less)

		valid, stable := validateStability(data, keys)

		results = append(results, StabilityResult{
			Algorithm:     algorithm.Name,
			Valid:         valid,
			StableOnInput: stable,
		})
	}

	return results
}

func validateStability(
	data []record,
	keys []int,
) (valid bool, stable bool) {
	// Since the validity and stability of the sorting results are two separate issues,
	// first it checks whether the result after sorting is even valid before
	// going further to detect whether it's stable.
	if len(data) != len(keys) {
		return false, false
	}

	seen := make([]bool, len(keys))
	stable = true

	for i, current := range data {
		originalIndex := current.originalIndex

		// Check whether the original record still exists.
		if originalIndex < 0 || originalIndex >= len(keys) {
			// out of bounds!
			return false, false
		}

		if seen[originalIndex] {
			// duplication!!
			return false, false
		}

		if current.key != keys[originalIndex] {
			return false, false
		}

		seen[originalIndex] = true

		if i == 0 {
			continue
		}

		previous := data[i-1]

		// Check sortedness.
		if previous.key > current.key {
			return false, false
		}

		// Check stability.
		if previous.key == current.key &&
			previous.originalIndex > current.originalIndex {
			stable = false
		}
	}

	return true, stable
}
