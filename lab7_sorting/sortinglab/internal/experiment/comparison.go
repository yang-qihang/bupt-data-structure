package experiment

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/yang-qihang/bupt-data-structure/lab7_sorting/sortinglab/internal/sorting"
)

type Stats struct {
	Mean float64
	Min  int64
	Max  int64
	// StdDev stands for standard deviation,
	// a statistical measure of how much a set of values varies around its mean.
	StdDev float64
}
type Config struct {
	Size int
	// Here, `Trails` represent the total number of trials to conduct
	Trials   int
	Seed     int64
	KeyRange int
}

type Result struct {
	Algorithm string
	// Here, `Trail` represents which particular trail produces this result
	Trial   int
	Size    int
	Metrics sorting.Metrics
}

type Summary struct {
	Algorithm   string
	Size        int
	Comparisons Stats
	Moves       Stats
}

// assumes the experiment completes successfully
// len(results) = TrialCount * AlgorithmCount
func Compare(config Config) ([]Result, error) {
	if config.Size < 0 {
		return nil, fmt.Errorf("input size cannot be negative")
	}

	if config.Trials <= 0 {
		return nil, fmt.Errorf("trial count must be positive")
	}

	if config.KeyRange <= 0 {
		return nil, fmt.Errorf("key range must be positive")
	}

	rng := rand.New(rand.NewPCG(uint64(config.Seed), 0))
	algorithms := sorting.Algorithms[int]()

	results := make([]Result, 0, config.Trials*len(algorithms))

	less := func(a, b int) bool {
		return a < b
	}

	for trial := 1; trial <= config.Trials; trial++ {
		original := generateDataset(
			rng,
			config.Size,
			config.KeyRange,
		)

		for _, algorithm := range algorithms {
			// Give each algorithm an independent copy
			// of the same dataset.
			data := slices.Clone(original)
			metrics := algorithm.Sort(data, less)

			results = append(results, Result{
				Algorithm: algorithm.Name,
				Trial:     trial,
				Size:      config.Size,
				Metrics:   metrics,
			})
		}
	}

	return results, nil
}

func Summarize(results []Result) []Summary {
	type groupKey struct {
		algorithm string
		size      int
	}

	// This maps every group key to a slice of results!
	groups := make(map[groupKey][]Result)

	// Preserve the order in which groups first appear.
	var order []groupKey

	for _, result := range results {
		key := groupKey{
			algorithm: result.Algorithm,
			size:      result.Size,
		}

		if _, exists := groups[key]; !exists {
			order = append(order, key)
		}

		groups[key] = append(groups[key], result)
	}

	summaries := make([]Summary, 0, len(groups))

	for _, key := range order {
		// a slice to the current group
		group := groups[key]

		comparisons := make([]int64, 0, len(group))
		moves := make([]int64, 0, len(group))

		for _, result := range group {
			comparisons = append(
				comparisons,
				result.Metrics.Comparisons,
			)

			moves = append(moves, result.Metrics.Moves)
		}

		summaries = append(summaries, Summary{
			Algorithm:   key.algorithm,
			Size:        key.size,
			Comparisons: calculateStats(comparisons),
			Moves:       calculateStats(moves),
		})
	}

	return summaries
}

// Stats = statistics that can be analyzed from the current metrics
// I calculate:
//  1. Mean
//  2. Min
//  3. Max
//  4. Standard Derivation
func calculateStats(values []int64) Stats {
	if len(values) == 0 {
		return Stats{}
	}

	minVal, maxVal := values[0], values[0]
	var sum float64

	for _, value := range values {
		sum += float64(value)
		minVal = min(minVal, value)
		maxVal = max(maxVal, value)
	}

	mean := sum / float64(len(values))

	var squaredDeviationSum float64

	for _, value := range values {
		deviation := float64(value) - mean
		squaredDeviationSum += deviation * deviation
	}

	variance := squaredDeviationSum / float64(len(values))

	return Stats{
		Mean:   mean,
		Min:    minVal,
		Max:    maxVal,
		StdDev: math.Sqrt(variance),
	}
}
