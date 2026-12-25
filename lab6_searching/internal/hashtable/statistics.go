package hashtable

import "fmt"

type Statistics struct {
	Count, Capacity                           int
	Collisions, CollisionPairs, MaxHomeBucket int
	MaxChain, LongestRun                      int
	TotalLength, MaxLength                    int
	ASL                                       float64
}

// Statistics uses successful searches for all keys with equal probability.
// Collisions counts excess keys at their original home addresses, before probing.
func (t *Table) Statistics() Statistics {
	s := Statistics{Count: len(t.records), Capacity: t.capacity}
	homes := make([]int, t.capacity)
	for _, record := range t.records {
		key, _ := Normalize(record.Pinyin)
		homes[Address(key, t.capacity, t.function)]++
		r, _ := t.Lookup(key)
		s.TotalLength += r.Length
		s.MaxLength = max(s.MaxLength, r.Length)
	}
	if s.Count > 0 {
		s.ASL = float64(s.TotalLength) / float64(s.Count)
	}
	for _, n := range homes {
		if n > 0 {
			s.Collisions += n - 1
		}
		s.CollisionPairs += n * (n - 1) / 2
		s.MaxHomeBucket = max(s.MaxHomeBucket, n)
	}
	if t.method == Chaining {
		s.MaxChain = s.MaxHomeBucket
		return s
	}
	// Scan twice so a cluster wrapping from m-1 to 0 is counted as one run.
	run := 0
	for i := 0; i < 2*t.capacity; i++ {
		if t.slots[i%t.capacity] != nil {
			run++
			s.LongestRun = max(s.LongestRun, min(run, t.capacity))
		} else {
			run = 0
		}
	}
	return s
}

func (s Statistics) CollisionRate() float64 {
	if s.Count == 0 {
		return 0
	}
	return float64(s.Collisions) / float64(s.Count)
}

// FindCollisionFree searches prime moduli for this particular finite key set.
// It does not promise collision freedom after adding another name.
func FindCollisionFree(records []Record, limit int) (*Table, error) {
	if limit < 2 || limit > 10007 {
		return nil, fmt.Errorf("search limit must be between 2 and 10007")
	}
	// Validate keys before entering the bounded search.
	if _, err := New(records, 61, Polynomial, Chaining); err != nil {
		return nil, err
	}
	for capacity := max(2, len(records)); capacity <= limit; capacity++ {
		if !isPrime(capacity) {
			continue
		}
		table, err := New(records, capacity, Polynomial, Chaining)
		if err != nil {
			return nil, err
		}
		if table.Statistics().Collisions == 0 {
			return table, nil
		}
	}
	return nil, fmt.Errorf("no collision-free prime modulus found up to %d", limit)
}
