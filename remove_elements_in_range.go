package sprint

func RemoveElementsInRange(arr []float64, from, to int) []float64 {
    if from < 0 {
        from = 0
    } else if from >= len(arr) {
        from = len(arr) - 1
    }
    if to < 0 {
        to = 0
    } else if to >= len(arr) {
        to = len(arr) - 1
    }

    if from > to {
        from, to = to, from
    }

    return append(arr[:from+1], arr[to:]...)
}