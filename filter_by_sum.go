package sprint

func FilterBySum(arr [][]int, limit int) [][]int {
    var filteredArr [][]int

    for _, subArr := range arr {
        sum := 0
        for _, num := range subArr {
            sum += num
        }
        if sum >= limit {
            filteredArr = append(filteredArr, subArr)
        }
    }

    return filteredArr
}

