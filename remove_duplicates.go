package sprint

func RemoveDuplicates(arr []int) []int {
    seen := make(map[int]bool)
    result := []int{}

    for _, value := range arr {
        if _, ok := seen[value]; !ok {
            seen[value] = true
            result = append(result, value)
        }
    }

    return result
}