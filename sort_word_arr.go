package sprint

import "sort"

func SortWordArr(a []string) []string {
    sort.Slice(a, func(i, j int) bool {
        return a[i] < a[j]
    })
    return a
}