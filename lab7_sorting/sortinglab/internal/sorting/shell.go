package sorting

func ShellSort[T any](data []T, less func(T, T) bool) Metrics {
	var metrics Metrics

	for _, gap := range generateGaps(len(data)) {
		gappedInsertionSort(data, gap, less, &metrics)
	}

	return metrics
}

func generateGaps(size int) []int {
	// Generates a decreasing sequence of positive
	// gaps ending in 1 for an input of size at
	// least 2.
	var gaps []int

	for gap := size / 2; gap >= 1; gap /= 2 {
		gaps = append(gaps, gap)
	}

	return gaps
}

func gappedInsertionSort[T any](
	data []T,
	gap int,
	less func(T, T) bool,
	metrics *Metrics,
) {
	// Invariant:
	// Before each iteration, every gap-separated
	// subsequence within data[:i] is sorted.
	for i := gap; i < len(data); i++ {

		metrics.Comparisons++
		if !less(data[i], data[i-gap]) {
			continue
		}

		currentVal := data[i]
		j := i - gap

		for {
			data[j+gap] = data[j]
			metrics.Moves++

			j -= gap

			// We imitate the do-while statement in C, or otherwise
			// if we use normal for, there would be one extra such comparison at the beginning!
			if j < 0 {
				break
			}

			metrics.Comparisons++
			if !less(currentVal, data[j]) {
				break
			}
		}

		data[j+gap] = currentVal
		metrics.Moves += 2
	}
}
