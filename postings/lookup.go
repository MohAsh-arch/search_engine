package postings

// BinarySearch returns the index of target in s and true, or -1 and false
// if target is not present. s must be sorted in ascending order; on
// unsorted input the result is undefined.

func BinarySearch(s []int, target int) (int, bool) {
	hi := len(s) - 1
	lo := 0

	for lo <= hi {
		mid := lo + (hi-lo)/2
		if s[mid] == target {
			return mid, true
		} else if s[mid] > target {
			hi = mid - 1
		} else {
			lo = mid + 1
		}
	}

	return -1, false

}

// LinearSearch returns the index of the first occurrence of target in s
// and true, or -1 and false if target is not present. s need not be sorted.

func LinearSearch(s []int, target int) (int, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == target {
			return i, true
		}
	}
	return -1, false
}
