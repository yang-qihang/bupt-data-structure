package hashtable

import "fmt"

type Method int

const (
	Chaining Method = iota
	Linear
	DoubleHashing
)

func (m Method) String() string {
	switch m {
	case Chaining:
		return "Chaining"
	case Linear:
		return "Linear probing"
	case DoubleHashing:
		return "Double hashing"
	default:
		return "Unknown"
	}
}

type entry struct {
	record Record
	key    string
	next   *entry
}

type Table struct {
	capacity int
	function Function
	method   Method
	records  []Record
	buckets  []*entry
	slots    []*entry
}

type SearchResult struct {
	Found     bool
	Record    Record
	Length    int
	Addresses []int
}

// New builds a complete table privately. The caller can commit it on success.
func New(records []Record, capacity int, function Function, method Method) (*Table, error) {
	if capacity < 2 || capacity > 10007 || !isPrime(capacity) {
		return nil, fmt.Errorf("capacity must be a prime between 2 and 10007")
	}
	if function < Sum || function > Polynomial || method < Chaining || method > DoubleHashing {
		return nil, fmt.Errorf("invalid hash function or collision method")
	}
	if method != Chaining && len(records) > capacity {
		return nil, fmt.Errorf("too many records for open addressing")
	}
	t := &Table{capacity: capacity, function: function, method: method,
		buckets: make([]*entry, capacity), slots: make([]*entry, capacity)}
	seen := make(map[string]bool)
	for _, record := range records {
		key, err := Normalize(record.Pinyin)
		if err != nil {
			return nil, err
		}
		if seen[key] {
			return nil, fmt.Errorf("duplicate pinyin key: %s", key)
		}
		seen[key] = true
		item := &entry{record: record, key: key}
		home := Address(key, capacity, function)
		if method == Chaining {
			// Append to keep insertion order and its search-length meaning.
			link := &t.buckets[home]
			for *link != nil {
				link = &(*link).next
			}
			*link = item
		} else {
			for i := 0; i < capacity; i++ {
				pos := t.probe(key, i)
				if t.slots[pos] == nil {
					t.slots[pos] = item
					break
				}
			}
		}
		t.records = append(t.records, record)
	}
	return t, nil
}

func (t *Table) probe(key string, attempt int) int {
	step := 1
	if t.method == DoubleHashing {
		// A nonzero step visits every slot because capacity is prime.
		step = 1 + Address(key, t.capacity-1, Weighted)
	}
	return (Address(key, t.capacity, t.function) + attempt*step) % t.capacity
}

func (t *Table) Lookup(pinyin string) (SearchResult, error) {
	key, err := Normalize(pinyin)
	if err != nil {
		return SearchResult{}, err
	}
	result := SearchResult{}
	if t.method == Chaining {
		home := Address(key, t.capacity, t.function)
		result.Addresses = append(result.Addresses, home)
		for p := t.buckets[home]; p != nil; p = p.next {
			result.Length++
			if p.key == key {
				result.Found, result.Record = true, p.record
				return result, nil
			}
		}
	} else {
		for i := 0; i < t.capacity; i++ {
			pos := t.probe(key, i)
			result.Addresses = append(result.Addresses, pos)
			// Probing an empty slot also costs one table access.
			result.Length++
			p := t.slots[pos]
			if p == nil {
				return result, nil
			}
			if p.key == key {
				result.Found, result.Record = true, p.record
				return result, nil
			}
		}
	}
	return result, nil
}

func (t *Table) Records() []Record  { return append([]Record(nil), t.records...) }
func (t *Table) Capacity() int      { return t.capacity }
func (t *Table) Function() Function { return t.function }
func (t *Table) Method() Method     { return t.method }

// Rows returns only nonempty addresses, with chain elements in search order.
func (t *Table) Rows() []string {
	var rows []string
	for i := 0; i < t.capacity; i++ {
		if t.method == Chaining {
			if t.buckets[i] == nil {
				continue
			}
			row := fmt.Sprintf("%3d:", i)
			for p := t.buckets[i]; p != nil; p = p.next {
				row += " -> " + p.key
			}
			rows = append(rows, row+" -> nil")
		} else if p := t.slots[i]; p != nil {
			rows = append(rows, fmt.Sprintf("%3d: %s (home %d)", i, p.key, Address(p.key, t.capacity, t.function)))
		}
	}
	return rows
}
