package hashtable

import (
	"fmt"
	"strings"
)

type Record struct{ Name, Pinyin string }

// Normalize removes word separators but rejects non-pinyin input.
func Normalize(s string) (string, error) {
	var out strings.Builder
	for _, c := range strings.ToLower(s) {
		switch {
		case c >= 'a' && c <= 'z':
			out.WriteRune(c)
		case c == ' ' || c == '\t' || c == '-' || c == '\'':
		default:
			return "", fmt.Errorf("pinyin must contain English letters, spaces, hyphens or apostrophes only")
		}
	}
	if out.Len() == 0 {
		return "", fmt.Errorf("pinyin must not be empty")
	}
	return out.String(), nil
}

type Function int

const (
	Sum Function = iota
	Weighted
	Polynomial
)

func (f Function) String() string {
	switch f {
	case Sum:
		return "Sum"
	case Weighted:
		return "Weighted"
	case Polynomial:
		return "Polynomial(31)"
	default:
		return "Unknown"
	}
}

// Address uses values a=1,...,z=26 and takes remainders during accumulation.
// Polynomial is the remainder of the base-31 integer represented by the key.
func Address(key string, capacity int, function Function) int {
	h := 0
	for i := 0; i < len(key); i++ {
		value := int(key[i]-'a') + 1
		switch function {
		case Sum:
			h = (h + value) % capacity
		case Weighted:
			h = (h + (i+1)*value) % capacity
		case Polynomial:
			h = (31*h + value) % capacity
		}
	}
	return h
}

func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for d := 2; d <= n/d; d++ {
		if n%d == 0 {
			return false
		}
	}
	return true
}
