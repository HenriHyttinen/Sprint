package sprint

func StrLength(s string) []int {
    runes := 0
    letters := 0
    result := []int{}
    for i, _ := range s {
        i = i
        runes++
    }
    letters = len(s)

    result = append(result, runes)
    result = append(result, letters)

    return result
}