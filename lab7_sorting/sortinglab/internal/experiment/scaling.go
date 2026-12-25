package experiment

import "fmt"

func CompareSizes(
	sizes []int,
	trialCount int,
	seed int64,
	keyRange int,
) ([]Result, error) {
	var results []Result

	for _, size := range sizes {
		config := Config{
			Size:     size,
			Trials:   trialCount,
			Seed:     seed,
			KeyRange: keyRange,
		}

		currentResults, err := Compare(config)

		if err != nil {
			return nil, fmt.Errorf(
				"experiment with input size %d: %w",
				size,
				err,
			)
		}

		results = append(results, currentResults...)
	}

	return results, nil
}
