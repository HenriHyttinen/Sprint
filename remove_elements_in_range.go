package sprint

func RemoveElementsInRange(arr []float64, from, to int) []float64 {

	if from < 0 {
		from = 0
	}

	if to > len(arr) {
		to = len(arr)
	}

	newarr := []float64{}
    if to < from {
        from, to = to, from
    }
    // fmt.Println("From, to: ", from, to)
    // fmt.Println("Len of arr: ", len(arr))
    for i := 0; i <= len(arr)-1; i++ {
        // fmt.Println("i: ", i)
        if i < from || i >= to {
            newarr = append(newarr, arr[i])
            // fmt.Println("Appended value: ", arr[i])
        }

    }
    return newarr
}