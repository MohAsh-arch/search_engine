package postings

import "testing"

func TestLinearSearch(t *testing.T) {
	tests := []struct {
		name      string
		s         []int
		target    int
		wantIndex int
		wantFound bool
	}{
		{"middle", []int{1, 2, 3, 4}, 3, 2, true},
		{"first", []int{1, 2, 3, 4}, 1, 0, true},
		{"last", []int{1, 2, 3, 4}, 4, 3, true},
		{"missing between", []int{1, 2, 4}, 3, -1, false},
		{"smaller than all", []int{2, 4, 6}, 1, -1, false},
		{"larger than all", []int{2, 4, 6}, 9, -1, false},
		{"single present", []int{5}, 5, 0, true},
		{"single absent", []int{5}, 3, -1, false},
		{"empty", []int{}, 7, -1, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotIndex, gotFound := LinearSearch(tc.s, tc.target)
			if gotIndex != tc.wantIndex || gotFound != tc.wantFound {
				t.Errorf("LinearSearch(%v, %d) = %d, %v; want %d, %v",
					tc.s, tc.target, gotIndex, gotFound, tc.wantIndex, tc.wantFound)
			}
		})
	}
}
