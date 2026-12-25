package dataset

import (
	"github.com/yang-qihang/bupt-data-structure/lab6_search/searchlab/internal/hashtable"
	"testing"
)

func TestScientistDataset(t *testing.T) {
	records := Scientists()
	if len(records) != 30 {
		t.Fatal(len(records))
	}
	for _, function := range []hashtable.Function{hashtable.Sum, hashtable.Weighted, hashtable.Polynomial} {
		for _, method := range []hashtable.Method{hashtable.Chaining, hashtable.Linear, hashtable.DoubleHashing} {
			table, err := hashtable.New(records, 61, function, method)
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range records {
				if r, err := table.Lookup(record.Pinyin); err != nil || !r.Found || r.Record != record {
					t.Fatalf("%s %s: %+v %v", function, method, r, err)
				}
			}
			if function == hashtable.Polynomial && method == hashtable.Chaining && table.Statistics().ASL > 2 {
				t.Fatal("required ASL exceeds 2")
			}
		}
	}
	table, err := hashtable.FindCollisionFree(records, 10007)
	if err != nil || table.Statistics().ASL != 1 {
		t.Fatalf("%v %v", table, err)
	}
	records[0].Name = "changed"
	if Scientists()[0].Name == "changed" {
		t.Fatal("shared dataset")
	}
}
