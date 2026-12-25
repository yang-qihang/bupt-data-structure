package sorting

func InsertionSort[T any](
	data []T,
	less func(T, T) bool,
) Metrics {

	var metrics Metrics

	for i := 1; i < len(data); i++ {
		// If it's not theh case where this element to insert is strictly less than the rightmost element
		// in the already sorted sequence, we won't need a search at all!

		metrics.Comparisons++

		if !less(data[i], data[i-1]) {
			continue
		}

		metrics.Moves++
		toInsert := data[i]
		data[i] = data[i-1]

		pos := i - 2

		for ; pos >= 0; pos-- {
			metrics.Comparisons++
			if !less(toInsert, data[pos]) {
				break
			}

			metrics.Moves++
			data[pos+1] = data[pos]
		}

		// Based on Yan's explanation in her book, we also take into accounts the
		// move of the element to be inserted to a temporary place and the final insertion
		metrics.Moves += 2
		data[pos+1] = toInsert
	}
	return metrics
}
