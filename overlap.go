package sprint

import (
	"sort"
)

func Overlap(arr1, arr2 []int) []int {
	sort.Ints(arr1)
	sort.Ints(arr2)
	result := []int{}
	i, j := 0, 0

	for i < len(arr1) && j < len(arr2) {
		if arr1[i] < arr2[j] {
			i++
		} else if arr1[i] > arr2[j] {
			j++
		} else {
			result = append(result, arr1[i])
			i++
			j++
		}
	}

	return result
}