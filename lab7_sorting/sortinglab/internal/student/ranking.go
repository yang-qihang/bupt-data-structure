package student

import (
	"fmt"

	"github.com/yang-qihang/bupt-data-structure/lab7_sorting/sortinglab/internal/sorting"
)

type RankedStudent struct {
	Student Student
	Total   int
	Rank    int
}

func RankStudents(students []Student) ([]RankedStudent, error) {
	ranking := make([]RankedStudent, len(students))

	count := 0
	if len(students) > 0 {
		count = len(students[0].Scores)
	}

	for i, s := range students {
		total, err := s.Total()

		if err != nil {
			return nil, err
		}

		if count != len(s.Scores) {
			return nil, fmt.Errorf("Inconsistent number of courses!")
		}

		ranking[i] = RankedStudent{
			Student: s,
			Total:   total,
		}
	}

	// We don't need the metrics, for this task.
	_ = sorting.MergeSort(ranking, func(a, b RankedStudent) bool {
		return a.Total > b.Total
	})

	for i := range ranking {
		if i > 0 && ranking[i].Total == ranking[i-1].Total {
			ranking[i].Rank = ranking[i-1].Rank
		} else {
			ranking[i].Rank = i + 1
		}
	}

	// generally there shouldn't be an error!
	return ranking, nil
}
