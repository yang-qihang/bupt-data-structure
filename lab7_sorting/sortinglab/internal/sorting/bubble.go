package sorting

func BubbleSort[T any](data []T, less func(T, T) bool) Metrics {

	metrics := Metrics{}

	// i is the index of the last element in the unsorted portion.
	for i := len(data) - 1; i >= 1; i-- {

		// Here we have the early termination optimization.
		hasSwapped := false

		// j is the index of the right element in the adjacent pair
		// being compared.
		for j := 1; j <= i; j++ {

			metrics.Comparisons += 1

			if less(data[j], data[j-1]) {
				data[j-1], data[j] = data[j], data[j-1]
				hasSwapped = true

				metrics.Moves += 3
			}
		}

		if !hasSwapped {
			break
		}
	}

	return metrics
}
