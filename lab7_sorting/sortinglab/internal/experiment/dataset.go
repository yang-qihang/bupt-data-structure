package experiment

import "math/rand/v2"

// Source determines how pseudorandom bits are generated.
// Rand determines how those bits are transformed into useful samples.
// generateDataset determines how those samples are assembled into experimental data.

func generateDataset(
	rng *rand.Rand,
	size int,
	keyRange int,
) []int {
	data := make([]int, size)

	for i := range data {
		// generate a non-negative pseudo-random number
		// in the half-open interval [0, n)
		data[i] = rng.IntN(keyRange)
	}

	return data
}
