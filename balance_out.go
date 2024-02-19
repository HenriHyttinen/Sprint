package sprint

func BalanceOut(arr []bool) []bool {
    trueCount := 0
    falseCount := 0
    for _, val := range arr {
        if val {
            trueCount++
        } else {
            falseCount++
        }
    }

    diff := trueCount - falseCount

    if diff == 0 {
        return arr
    }

    var valueToAdd bool
    if diff > 0 {
        valueToAdd = false 
    } else {
        valueToAdd = true 
    }

    for diff != 0 {
        arr = append(arr, valueToAdd)
        if diff > 0 {
            falseCount++
        } else {
            trueCount++
        }
        diff = trueCount - falseCount
    }

    return arr
}