package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/yang-qihang/bupt-data-structure/lab7_sorting/sortinglab/internal/experiment"
)

const (
	minDatasetSize = 100
	maxDatasetSize = 10000
	minTrials      = 5
	maxTrials      = 100
	maxKeyRange    = 1000000
	maxSizeCount   = 10
	maxTestKeys    = 1000
)

// Collect the parameters shared by the comparison and scaling experiments.
func (a *App) readExperimentParameters() (trials int, seed int64, keyRange int, err error) {
	trials, err = a.readInt(
		fmt.Sprintf("Number of trials (%d-%d): ", minTrials, maxTrials),
		minTrials, maxTrials,
	)
	if err != nil {
		return
	}
	seed, err = a.readSeed("Random seed [42]: ")
	if err != nil {
		return
	}
	keyRange, err = a.readInt(
		fmt.Sprintf("Key range (1-%d): ", maxKeyRange), 1, maxKeyRange,
	)
	return
}

func (a *App) runComparison() error {
	size, err := a.readInt(
		fmt.Sprintf("Input size (%d-%d): ", minDatasetSize, maxDatasetSize),
		minDatasetSize, maxDatasetSize,
	)
	if err != nil {
		return err
	}

	trials, seed, keyRange, err := a.readExperimentParameters()
	if err != nil {
		return err
	}

	config := experiment.Config{
		Size:     size,
		Trials:   trials,
		Seed:     seed,
		KeyRange: keyRange,
	}

	fmt.Fprintf(a.out, "\nRunning %d trials with %d elements (seed=%d, keys in [0, %d))...\n",
		config.Trials, config.Size, config.Seed, config.KeyRange)

	results, err := experiment.Compare(config)
	if err != nil {
		return err
	}
	if err := a.printResults(results); err != nil {
		return err
	}
	return a.printSummaries(experiment.Summarize(results))
}

func (a *App) runScaling() error {
	var sizes []int
	for {
		var err error
		sizes, err = a.readInts(
			"Input sizes separated by spaces (e.g. 100 200 500): ",
			1, maxSizeCount,
		)
		if err != nil {
			return err
		}

		valid := true
		for _, size := range sizes {
			if size < minDatasetSize || size > maxDatasetSize {
				valid = false
				break
			}
		}
		if valid {
			break
		}
		fmt.Fprintf(a.out, "Each input size must be between %d and %d.\n",
			minDatasetSize, maxDatasetSize)
	}

	trials, seed, keyRange, err := a.readExperimentParameters()
	if err != nil {
		return err
	}

	fmt.Fprintf(a.out, "\nRunning %d trials per size (seed=%d, keys in [0, %d))...\n",
		trials, seed, keyRange)

	results, err := experiment.CompareSizes(sizes, trials, seed, keyRange)
	if err != nil {
		return err
	}

	// The summaries group observations by algorithm and input size.
	return a.printSummaries(experiment.Summarize(results))
}

func (a *App) runStability() error {
	fmt.Fprintln(a.out, "Enter keys with duplicates to test whether their original order is preserved.")
	keys, err := a.readInts(
		"Keys (press Enter for 3 1 3 1 2 2): ", 0, maxTestKeys,
	)
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		keys = []int{3, 1, 3, 1, 2, 2}
	}

	fmt.Fprintln(a.out, "\nInput:", keys)
	fmt.Fprintln(a.out, "Stability test")

	w := tabwriter.NewWriter(a.out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "Algorithm\tValid output\tStable on input")
	for _, result := range experiment.CheckStability(keys) {
		stability := "No"
		if !result.Valid {
			stability = "N/A"
		} else if result.StableOnInput {
			stability = "Yes"
		}
		fmt.Fprintf(w, "%s\t%t\t%s\n", result.Algorithm, result.Valid, stability)
	}
	if err := w.Flush(); err != nil {
		return err
	}

	fmt.Fprintln(a.out, "\nPreserving order on this input does not prove general stability.")
	return nil
}

func (a *App) printResults(results []experiment.Result) error {
	fmt.Fprintln(a.out, "\nIndividual trial results")
	w := tabwriter.NewWriter(a.out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "Trial\tSize\tAlgorithm\tComparisons\tMoves")
	for _, result := range results {
		fmt.Fprintf(w, "%d\t%d\t%s\t%d\t%d\n",
			result.Trial, result.Size, result.Algorithm,
			result.Metrics.Comparisons, result.Metrics.Moves)
	}
	return w.Flush()
}

func (a *App) printSummaries(summaries []experiment.Summary) error {
	// Separate tables keep each metric readable in smaller terminals.
	for _, metric := range []struct {
		title string
		stats func(experiment.Summary) experiment.Stats
	}{
		{"Key comparisons", func(s experiment.Summary) experiment.Stats { return s.Comparisons }},
		{"Data movements", func(s experiment.Summary) experiment.Stats { return s.Moves }},
	} {
		fmt.Fprintf(a.out, "\n%s\n", metric.title)
		w := tabwriter.NewWriter(a.out, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "Size\tAlgorithm\tMean\tMin\tMax\tStdDev")
		for _, summary := range summaries {
			stats := metric.stats(summary)
			fmt.Fprintf(w, "%d\t%s\t%.2f\t%d\t%d\t%.2f\n",
				summary.Size, summary.Algorithm,
				stats.Mean, stats.Min, stats.Max, stats.StdDev)
		}
		if err := w.Flush(); err != nil {
			return err
		}
	}
	return nil
}
