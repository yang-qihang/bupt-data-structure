package student

import "fmt"

type Student struct {
	ID     string
	Name   string
	Scores []int
}

func (s Student) Total() (int, error) {
	total := 0

	for _, score := range s.Scores {
		if score < 0 || score > 100 {
			return 0, fmt.Errorf(
				"invalid score for student %s: %d", s.ID, score,
			)
		}
		total += score
	}

	return total, nil
}
