package sprint

func RemoveElementsInRange(arr []float64, from, to int) []float64 {
    newarr := []float64{}
	if from < 0 {
        from = 0
    }
    if to > len(arr) {
        to = len(arr)
    }

	for i := 0; i <= len(arr)-1; i++ {
		if i < from || i >= to {
			newarr = append(newarr, arr[i])
		}
	}
	return newarr
}