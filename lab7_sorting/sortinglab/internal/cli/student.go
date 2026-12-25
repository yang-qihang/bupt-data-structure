package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/yang-qihang/bupt-data-structure/lab7_sorting/sortinglab/internal/student"
)

const (
	maxStudents = 1000
	maxCourses  = 100
)

func (a *App) runStudentRanking() error {
	n, err := a.readInt(
		fmt.Sprintf("Number of students (1-%d): ", maxStudents), 1, maxStudents,
	)
	if err != nil {
		return err
	}
	m, err := a.readInt(
		fmt.Sprintf("Number of courses (1-%d): ", maxCourses), 1, maxCourses,
	)
	if err != nil {
		return err
	}

	students, err := a.readStudents(n, m)
	if err != nil {
		return err
	}
	ranking, err := student.RankStudents(students)
	if err != nil {
		return err
	}
	return a.printRanking(ranking)
}

func (a *App) readStudents(n, m int) ([]student.Student, error) {
	students := make([]student.Student, 0, n)
	for i := 0; i < n; i++ {
		fmt.Fprintf(a.out, "\nStudent %d of %d\n", i+1, n)

		id, err := a.readNonEmpty("Student ID: ")
		if err != nil {
			return nil, err
		}
		name, err := a.readNonEmpty("Name: ")
		if err != nil {
			return nil, err
		}

		var scores []int
		for {
			scores, err = a.readInts(
				fmt.Sprintf("Enter %d scores separated by spaces: ", m), m, m,
			)
			if err != nil {
				return nil, err
			}
			valid := true
			for _, score := range scores {
				if score < 0 || score > 100 {
					valid = false
					break
				}
			}
			if valid {
				break
			}
			fmt.Fprintln(a.out, "Each score must be between 0 and 100.")
		}

		students = append(students, student.Student{
			ID:     id,
			Name:   name,
			Scores: scores,
		})
	}
	return students, nil
}

func (a *App) printRanking(ranking []student.RankedStudent) error {
	fmt.Fprintln(a.out, "\nRanking by total score")
	if len(ranking) == 0 {
		fmt.Fprintln(a.out, "No students.")
		return nil
	}
	// tabwriter.Writer, provided by the standard library package text/tabwriter.
	// Its purpose is to automatically align columns when printing tables.
	w := tabwriter.NewWriter(a.out, 0, 4, 2, ' ', 0)
	fmt.Fprint(w, "Rank\tStudent ID\tName\tTotal")
	for i := range ranking[0].Student.Scores {
		// we only use the index here, not the content
		fmt.Fprintf(w, "\tCourse %d", i+1)
	}
	fmt.Fprintln(w)

	for _, record := range ranking {
		fmt.Fprintf(w, "%d\t%s\t%s\t%d",
			record.Rank, record.Student.ID, record.Student.Name, record.Total)
		for _, score := range record.Student.Scores {
			fmt.Fprintf(w, "\t%d", score)
		}
		fmt.Fprintln(w)
	}
	return w.Flush()
}
