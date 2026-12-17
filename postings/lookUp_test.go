package postings

import (
	"fmt"
	"testing"
)

func TestBinarySearch(t *testing.T) {
	tests := []struct {
		name      string
		s         []int
		target    int
		wantIndex int
		wantFound bool
	}{
		{"middle", []int{1, 2, 3, 4}, 3, 2, true},
		{"missing between", []int{1, 2, 4}, 3, -1, false},
		{"single present", []int{5}, 5, 0, true},
		{"single absent", []int{5}, 3, -1, false},
		{"first", []int{2, 4, 6, 8}, 2, 0, true},
		{"last", []int{2, 4, 6, 8}, 8, 3, true},
		{"smaller than all", []int{2, 4, 6, 8}, 1, -1, false},
		{"larger than all", []int{2, 4, 6, 8}, 9, -1, false},
		{"empty", []int{}, 7, -1, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotIndex, gotFound := BinarySearch(tc.s, tc.target)
			if gotIndex != tc.wantIndex || gotFound != tc.wantFound {
				t.Errorf("BinarySearch(%v, %d) = %d, %v; want %d, %v",
					tc.s, tc.target, gotIndex, gotFound, tc.wantIndex, tc.wantFound)
			}
		})
	}
}

// Results are stored in package variables so the compiler
// cannot throw the calls away as unused.
var (
	sinkIndex int
	sinkFound bool
)

// makeSorted returns {0, 2, 4, ...}, n even numbers in order.
func makeSorted(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = i * 2
	}
	return s
}

func BenchmarkLookup(b *testing.B) {
	for _, n := range []int{8, 12, 16, 24, 32, 48, 64, 1024, 1_000_000} {
		s := makeSorted(n)
		target := n*2 - 1 // odd and larger than every element: missing, worst case

		b.Run(fmt.Sprintf("linear/n=%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				sinkIndex, sinkFound = LinearSearch(s, target)
			}
		})
		b.Run(fmt.Sprintf("binary/n=%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				sinkIndex, sinkFound = BinarySearch(s, target)
			}
		})
	}
}
