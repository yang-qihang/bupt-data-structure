package sorting

func SelectionSort[T any](data []T, less func(T, T) bool) Metrics {
	var metrics Metrics

	// Invariant: data[:i] contains the i smallest elements in sorted order.
	// During each iteration, we place the smallest remaining element at index i.
	for i := 0; i < len(data)-1; i++ {
		// Invariant: indexOfMin is the index of a minimum element in data[i:j].
		indexOfMin := i
		for j := i + 1; j < len(data); j++ {
			metrics.Comparisons++
			if less(data[j], data[indexOfMin]) {
				indexOfMin = j
			}
		}

		if indexOfMin != i {
			// If it's the case where the i-th smallest element isn't in the i-th position currently
			// we need to swap
			data[i], data[indexOfMin] = data[indexOfMin], data[i]
			// Conventionally, a swap is counted as three element moves,
			// regardless of how the compiler implements it.
			metrics.Moves += 3
		}
	}

	return metrics
}
