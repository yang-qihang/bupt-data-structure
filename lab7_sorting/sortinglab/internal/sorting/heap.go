package sorting

func HeapSort[T any](data []T, less func(T, T) bool) Metrics {
	var metrics Metrics

	buildHeap(data, less, &metrics)

	for end := len(data) - 1; end > 0; end-- {
		// end denotes the index of the location where
		// we are trying to extract the maximum
		// element and put into
		data[0], data[end] = data[end], data[0]
		metrics.Moves += 3

		siftDown(data[:end], 0, less, &metrics)
	}

	return metrics
}

func buildHeap[T any](data []T, less func(T, T) bool, metrics *Metrics) {
	for i := len(data)/2 - 1; i >= 0; i-- {
		siftDown(data, i, less, metrics)
	}
}

func siftDown[T any](
	data []T,
	root int,
	less func(T, T) bool,
	metrics *Metrics,
) {
	// This is the fundamental operation upon which both heap construction and heap sort depend.
	//
	// Its contract is:
	// Precondition:
	//   the left and right subtrees of root,
	//   if present, are already max-heaps.
	// Postcondition:
	//   the entire subtree rooted at root is
	//   a max-heap.
	//
	// Also, to reduce unnecessary assignments, the hole-filling approach is used.

	toPlace := data[root]
	child := root*2 + 1

	// For each iteration:
	// left child = 2 * (root + 1) - 1 = 2 * root + 1
	for child < len(data) {
		if child < len(data)-1 {
			metrics.Comparisons++
			if less(data[child], data[child+1]) {
				child++
			}
		}

		metrics.Comparisons++
		if !less(toPlace, data[child]) {
			break
		}

		metrics.Moves++
		data[root] = data[child]

		// update the root
		root = child
		child = 2*child + 1
	}

	metrics.Moves += 2
	data[root] = toPlace
}
