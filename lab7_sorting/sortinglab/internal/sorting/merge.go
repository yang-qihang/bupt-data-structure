package sorting

func MergeSort[T any](data []T, less func(T, T) bool) Metrics {
	var metrics Metrics
	mergeSort(data, less, &metrics)
	return metrics
}

func mergeSort[T any](
	data []T,
	less func(T, T) bool,
	metrics *Metrics,
) {
	if len(data) <= 1 {
		return
	}

	mid := len(data) / 2

	mergeSort(data[:mid], less, metrics)
	mergeSort(data[mid:], less, metrics)

	tmpResult := make([]T, 0, len(data))
	leftPos, rightPos := 0, mid

	for leftPos < mid && rightPos < len(data) {
		metrics.Comparisons++

		if !less(data[rightPos], data[leftPos]) {
			tmpResult = append(tmpResult, data[leftPos])
			leftPos++
		} else {
			tmpResult = append(tmpResult, data[rightPos])
			rightPos++
		}
	}

	tmpResult = append(tmpResult, data[leftPos:mid]...)
	tmpResult = append(tmpResult, data[rightPos:]...)

	copy(data, tmpResult)

	// Each element is copied into the temporary buffer
	// and then copied back into the original slice.
	metrics.Moves += 2 * int64(len(data))
}
