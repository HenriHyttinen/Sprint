package sprint

func LongestCommonSubstr(str1, str2 string) string {
    m, n := len(str1), len(str2)
    maxLength := 0
    endingIndex := 0
    lengthTable := make([][]int, m+1)
    for i := range lengthTable {
        lengthTable[i] = make([]int, n+1)
    }

    for i := 1; i <= m; i++ {
        for j := 1; j <= n; j++ {
            if str1[i-1] == str2[j-1] {
                lengthTable[i][j] = lengthTable[i-1][j-1] + 1
                if lengthTable[i][j] > maxLength {
                    maxLength = lengthTable[i][j]
                    endingIndex = i
                }
            }
        }
    }
    if maxLength == 0 {
        return ""
    }
    return str1[endingIndex-maxLength : endingIndex]
}