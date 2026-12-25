package student

import (
	"reflect"
	"testing"
)

func TestRankStudents(t *testing.T) {
	alice := Student{
		ID: "001", Name: "Alice", Scores: []int{90, 95},
	}
	bob := Student{
		ID: "002", Name: "Bob", Scores: []int{80, 85},
	}
	carol := Student{
		ID: "003", Name: "Carol", Scores: []int{100, 90},
	}

	tests := []struct {
		name     string
		students []Student
		want     []RankedStudent
	}{
		{
			name:     "empty input",
			students: []Student{},
			want:     []RankedStudent{},
		},
		{
			name:     "single student",
			students: []Student{alice},
			want: []RankedStudent{
				{Student: alice, Total: 185, Rank: 1},
			},
		},
		{
			name:     "multiple students",
			students: []Student{alice, bob, carol},
			want: []RankedStudent{
				{Student: carol, Total: 190, Rank: 1},
				{Student: alice, Total: 185, Rank: 2},
				{Student: bob, Total: 165, Rank: 3},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RankStudents(tt.students)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			assertRanking(t, got, tt.want)
		})
	}
}

func TestTiedScores(t *testing.T) {
	alice := Student{
		ID: "001", Name: "Alice", Scores: []int{90, 90},
	}
	bob := Student{
		ID: "002", Name: "Bob", Scores: []int{100, 80},
	}
	carol := Student{
		ID: "003", Name: "Carol", Scores: []int{95, 95},
	}
	david := Student{
		ID: "004", Name: "David", Scores: []int{80, 80},
	}

	students := []Student{alice, bob, carol, david}

	want := []RankedStudent{
		{Student: carol, Total: 190, Rank: 1},
		{Student: alice, Total: 180, Rank: 2},
		{Student: bob, Total: 180, Rank: 2},
		{Student: david, Total: 160, Rank: 4},
	}

	got, err := RankStudents(students)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertRanking(t, got, want)
}

func TestInvalidScores(t *testing.T) {
	tests := []struct {
		name     string
		students []Student
	}{
		{
			name: "negative score",
			students: []Student{
				{ID: "001", Name: "Alice", Scores: []int{90, -1}},
			},
		},
		{
			name: "score exceeds maximum",
			students: []Student{
				{ID: "001", Name: "Alice", Scores: []int{90, 101}},
			},
		},
		{
			name: "inconsistent number of courses",
			students: []Student{
				{ID: "001", Name: "Alice", Scores: []int{90, 80}},
				{ID: "002", Name: "Bob", Scores: []int{95}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := RankStudents(tt.students)

			if err == nil {
				t.Fatal("expected an error, but got nil")
			}
		})
	}
}

func assertRanking(t *testing.T, got, want []RankedStudent) {
	// Helper marks the calling function as a test helper function.
	// When printing file and line information, that function will be skipped.
	// Helper may be called simultaneously from multiple goroutines.
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf(
			"expected %d records, got %d",
			len(want), len(got),
		)
	}

	for i := range want {
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Errorf(
				"record %d: expected %+v, got %+v",
				i, want[i], got[i],
			)
		}
	}
}
