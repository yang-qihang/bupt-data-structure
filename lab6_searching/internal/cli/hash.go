package cli

import (
	"fmt"
	"strings"

	"github.com/yang-qihang/bupt-data-structure/lab6_search/searchlab/internal/dataset"
	"github.com/yang-qihang/bupt-data-structure/lab6_search/searchlab/internal/hashtable"
)

const defaultCapacity = 61

func (a *App) hashOperation(choice int) error {
	if choice == 1 {
		return a.buildTable(dataset.Scientists())
	}
	if choice == 2 {
		return a.createCustomTable()
	}
	if a.table == nil {
		return fmt.Errorf("build a table first")
	}
	switch choice {
	case 3:
		a.printTable(a.table)
	case 4:
		line, err := a.readLine("Pinyin (or 'cancel'): ")
		if err != nil {
			return err
		}
		if strings.EqualFold(line, "cancel") {
			return errCancelled
		}
		result, err := a.table.Lookup(line)
		if err != nil {
			return err
		}
		fmt.Fprintf(a.out, "Found: %t\n", result.Found)
		if result.Found {
			fmt.Fprintf(a.out, "Name: %s\nPinyin: %s\n", result.Record.Name, result.Record.Pinyin)
		}
		fmt.Fprintf(a.out, "Visited addresses: %v\nSearch length: %d\n", result.Addresses, result.Length)
		fmt.Fprintln(a.out, "Chaining counts key comparisons; open addressing counts probes (including empty slots).")
	case 5, 6:
		return a.compareTables(choice)
	case 7:
		table, err := hashtable.FindCollisionFree(a.table.Records(), 10007)
		if err != nil {
			return err
		}
		fmt.Fprintln(a.out, "First collision-free prime modulus for this dataset (fixed base 31):")
		a.printTable(table)
		fmt.Fprintln(a.out, "This result applies only to these keys. The current table is kept.")
	case 8:
		for i, record := range a.table.Records() {
			fmt.Fprintf(a.out, "%2d. %s | %s\n", i+1, record.Name, record.Pinyin)
		}
	}
	return nil
}

func (a *App) buildTable(records []hashtable.Record) error {
	candidate, err := hashtable.New(records, defaultCapacity, hashtable.Polynomial, hashtable.Chaining)
	if err != nil {
		return err
	}
	// The compulsory task requires successful ASL <= 2 for the submitted dataset.
	if s := candidate.Statistics(); s.ASL > 2 {
		return fmt.Errorf("ASL %.3f exceeds 2 with m=61; existing table kept. Try different keys or inspect the hash function", s.ASL)
	}
	a.table = candidate
	fmt.Fprintln(a.out, "Table built successfully (30 pinyin names).")
	a.printStatistics(candidate)
	return nil
}

func (a *App) createCustomTable() error {
	fmt.Fprintln(a.out, "Enter exactly 30 records as: display name | pinyin")
	fmt.Fprintln(a.out, "Pinyin is the unique key. Type 'cancel' to keep the existing table.")
	records := make([]hashtable.Record, 0, 30)
	seen := make(map[string]bool)
	for len(records) < 30 {
		line, err := a.readLine(fmt.Sprintf("Name %d/30: ", len(records)+1))
		if err != nil {
			return err
		}
		if strings.EqualFold(line, "cancel") {
			return errCancelled
		}
		name, pinyin, ok := strings.Cut(line, "|")
		if !ok || strings.TrimSpace(name) == "" {
			fmt.Fprintln(a.out, "Use: display name | pinyin")
			continue
		}
		key, err := hashtable.Normalize(pinyin)
		if err != nil {
			fmt.Fprintln(a.out, "Error:", err)
			continue
		}
		if seen[key] {
			fmt.Fprintln(a.out, "Duplicate pinyin key; enter a different name.")
			continue
		}
		seen[key] = true
		records = append(records, hashtable.Record{Name: strings.TrimSpace(name), Pinyin: strings.TrimSpace(pinyin)})
	}
	return a.buildTable(records)
}

func (a *App) compareTables(choice int) error {
	fmt.Fprintln(a.out, "Same 30 names, same insertion order, same capacity m=61.")
	if choice == 5 {
		fmt.Fprintln(a.out, "Collision method fixed: chaining.")
	} else {
		fmt.Fprintln(a.out, "Primary hash fixed: Polynomial(31). Secondary step: 1 + Weighted(key) mod 60.")
	}
	fmt.Fprintf(a.out, "%-18s %5s %7s %7s %5s %5s %5s\n", "Variant", "Clash", "Rate", "ASL", "MaxL", "Chain", "Run")
	for i := 0; i < 3; i++ {
		function, method := hashtable.Polynomial, hashtable.Chaining
		label := ""
		if choice == 5 {
			function = hashtable.Function(i)
			label = function.String()
		} else {
			method = hashtable.Method(i)
			label = method.String()
		}
		table, err := hashtable.New(a.table.Records(), defaultCapacity, function, method)
		if err != nil {
			return err
		}
		s := table.Statistics()
		fmt.Fprintf(a.out, "%-18s %5d %6.1f%% %7.3f %5d %5d %5d\n", label, s.Collisions, 100*s.CollisionRate(), s.ASL, s.MaxLength, s.MaxChain, s.LongestRun)
	}
	fmt.Fprintln(a.out, "Clash = n - distinct home addresses; Rate = Clash/n.")
	fmt.Fprintln(a.out, "ASL = successful search length averaged over all keys, with equal probability.")
	fmt.Fprintln(a.out, "Chain = longest linked list; Run = longest circular occupied run (0 = not applicable).")
	return nil
}

func (a *App) printStatistics(table *hashtable.Table) {
	s := table.Statistics()
	fmt.Fprintf(a.out, "Names: %d; capacity: %d; load factor: %.3f\n", s.Count, s.Capacity, float64(s.Count)/float64(s.Capacity))
	fmt.Fprintf(a.out, "Hash: %s; collision method: %s\n", table.Function(), table.Method())
	fmt.Fprintf(a.out, "Home collisions: %d (%.1f%%); collision pairs: %d; largest home bucket: %d\n", s.Collisions, 100*s.CollisionRate(), s.CollisionPairs, s.MaxHomeBucket)
	fmt.Fprintf(a.out, "Successful ASL: %d/%d = %.3f; maximum length: %d; target ASL <= 2: %t\n", s.TotalLength, s.Count, s.ASL, s.MaxLength, s.ASL <= 2)
	fmt.Fprintf(a.out, "Longest chain: %d; longest circular occupied run: %d\n", s.MaxChain, s.LongestRun)
}

func (a *App) printTable(table *hashtable.Table) {
	a.printStatistics(table)
	fmt.Fprintln(a.out, "Nonempty addresses (0-based):")
	for _, row := range table.Rows() {
		fmt.Fprintln(a.out, row)
	}
	fmt.Fprintln(a.out, "All omitted addresses are empty.")
}
