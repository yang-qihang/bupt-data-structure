package sorting

type Metrics struct {
	Comparisons int64
	Moves       int64
}

// A newtype for a sorting function
// such a function should take in a data slice, a function
// that defines the ordering for the type to compare
// and returns an instance of the metric type which provides info
// such as the number of comparisons or the total moves that take place.
//
// Here the use of the less parameter is an example of
// separating mechanism from policy
type SortFunc[T any] func(
	data []T,
	less func(T, T) bool,
) Metrics

// Every sorting algorithm should come with its name
// and the implementation (which is a function)
type Algorithm[T any] struct {
	Name string
	Sort SortFunc[T]
}

func Algorithms[T any]() []Algorithm[T] {
	return []Algorithm[T]{
		{Name: "Insertion Sort", Sort: InsertionSort[T]},
		{Name: "Shell Sort", Sort: ShellSort[T]},
		{Name: "Bubble Sort", Sort: BubbleSort[T]},
		{Name: "Quick Sort", Sort: QuickSort[T]},
		{Name: "Selection Sort", Sort: SelectionSort[T]},
		{Name: "Heap Sort", Sort: HeapSort[T]},
		{Name: "Merge Sort", Sort: MergeSort[T]},
	}
}
