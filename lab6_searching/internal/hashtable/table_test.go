package hashtable

import (
	"math"
	"strings"
	"testing"
)

func records(keys ...string) []Record {
	result := make([]Record, len(keys))
	for i, k := range keys {
		result[i] = Record{Name: k, Pinyin: k}
	}
	return result
}

func TestKnownCollisionLengths(t *testing.T) {
	for _, tc := range []struct {
		method                    Method
		total, maxLength, missing int
	}{
		{Chaining, 6, 3, 3}, {Linear, 6, 3, 4}, {DoubleHashing, 5, 2, 2},
	} {
		t.Run(tc.method.String(), func(t *testing.T) {
			table, err := New(records("a", "f", "k"), 5, Sum, tc.method)
			if err != nil {
				t.Fatal(err)
			}
			s := table.Statistics()
			if s.TotalLength != tc.total || s.MaxLength != tc.maxLength || s.Collisions != 2 || s.CollisionPairs != 3 || s.MaxHomeBucket != 3 {
				t.Fatalf("%+v", s)
			}
			r, err := table.Lookup("p")
			if err != nil || r.Found || r.Length != tc.missing {
				t.Fatalf("missing: %+v, %v", r, err)
			}
			for _, key := range []string{"a", "f", "k"} {
				r, err := table.Lookup(strings.ToUpper(key))
				if err != nil || !r.Found || r.Record.Name != key {
					t.Fatalf("lookup %s: %+v %v", key, r, err)
				}
			}
		})
	}
}

func TestFullTableAndWraparoundCluster(t *testing.T) {
	for _, method := range []Method{Linear, DoubleHashing} {
		table, err := New(records("a", "b", "c", "d", "e"), 5, Sum, method)
		if err != nil {
			t.Fatal(err)
		}
		r, _ := table.Lookup("z")
		if r.Found || r.Length != 5 || table.Statistics().LongestRun != 5 {
			t.Fatalf("%s %+v", method, r)
		}
	}
	table, _ := New(records("d", "i", "n"), 5, Sum, Linear)
	if got := table.Statistics().LongestRun; got != 3 {
		t.Fatal(got)
	}
}

func TestNormalizeAndValidation(t *testing.T) {
	for _, text := range []string{"A Lan Tu Ling", "a-lan-tu-ling", "a'lan'tu'ling"} {
		if key, err := Normalize(text); err != nil || key != "alantuling" {
			t.Fatalf("%s: %s %v", text, key, err)
		}
	}
	for _, text := range []string{"", " -- ", "图灵", "name1", "a_b"} {
		if _, err := Normalize(text); err == nil {
			t.Fatal(text)
		}
	}
	for _, tc := range []struct {
		data     []Record
		capacity int
		function Function
		method   Method
	}{
		{records("a", "A"), 5, Sum, Chaining},
		{records("a b", "ab"), 5, Sum, Chaining},
		{records("图灵"), 5, Sum, Chaining},
		{records("a"), 4, Sum, Chaining},
		{records("a"), 1, Sum, Chaining},
		{records("a"), 5, Function(99), Chaining},
		{records("a"), 5, Sum, Method(99)},
		{records("a", "b", "c"), 2, Sum, Linear},
	} {
		if _, err := New(tc.data, tc.capacity, tc.function, tc.method); err == nil {
			t.Fatalf("accepted %+v", tc)
		}
	}
}

func TestEmptyTableAndRecordsCopy(t *testing.T) {
	table, _ := New(nil, 5, Polynomial, Chaining)
	s := table.Statistics()
	r, _ := table.Lookup("a")
	if s.ASL != 0 || math.IsNaN(s.CollisionRate()) || r.Length != 0 || r.Found {
		t.Fatalf("%+v %+v", s, r)
	}
	if _, err := table.Lookup("!"); err == nil {
		t.Fatal("invalid query")
	}
	original := records("a")
	table, _ = New(original, 5, Sum, Chaining)
	original[0].Pinyin = "b"
	copy := table.Records()
	copy[0].Pinyin = "c"
	if r, _ := table.Lookup("a"); !r.Found {
		t.Fatal("records were aliased")
	}
}

func TestCollisionFreeSearch(t *testing.T) {
	table, err := FindCollisionFree(records("a", "f", "k"), 101)
	if err != nil || table.Statistics().Collisions != 0 || table.Statistics().ASL != 1 {
		t.Fatalf("%v %v", table, err)
	}
	if _, err := FindCollisionFree(records("a", "d", "g"), 3); err == nil {
		t.Fatal("expected bounded failure")
	}
	if _, err := FindCollisionFree(records("a", "A"), 101); err == nil {
		t.Fatal("duplicate keys")
	}
}
