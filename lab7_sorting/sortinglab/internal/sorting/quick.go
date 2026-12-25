package sorting

func QuickSort[T any](
	data []T,
	less func(T, T) bool,
) Metrics {
	var metrics Metrics
	quickSort(data, less, &metrics)
	return metrics
}

func quickSort[T any](
	data []T,
	less func(T, T) bool,
	metrics *Metrics,
) {
	if len(data) <= 1 {
		return
	}

	pivotIndex := partition(data, less, metrics)

	quickSort(data[:pivotIndex], less, metrics)
	quickSort(data[pivotIndex+1:], less, metrics)
}

func partition[T any](
	data []T,
	less func(T, T) bool,
	metrics *Metrics,
) int {
	pivot := data[0]
	metrics.Moves++

	pLow, pHigh := 0, len(data)-1

	for pLow < pHigh {
		// Find an element smaller than the pivot.
		for pLow < pHigh {
			// NOTE:
			// The code here could have put the two conditions (less & pLow < pHigh)
			// in one place and connect them using && which will correct short-circuit.
			//
			// But that would be inconvenient for counting the number of comparisons that happen
			// which is why it is broken down into two parts.
			metrics.Comparisons++

			if less(data[pHigh], pivot) {
				break
			}
			pHigh--
		}

		if pLow == pHigh {
			break
		}

		// Fill the hole at pLow.
		data[pLow] = data[pHigh]
		metrics.Moves++
		pLow++

		// Find an element greater than the pivot.
		for pLow < pHigh {
			metrics.Comparisons++

			if less(pivot, data[pLow]) {
				break
			}
			pLow++
		}

		if pLow == pHigh {
			break
		}

		// Fill the hole at pHigh.
		data[pHigh] = data[pLow]
		metrics.Moves++
		pHigh--
	}

	// Fill the remaining hole with the pivot.
	data[pLow] = pivot
	metrics.Moves++

	return pLow
}
