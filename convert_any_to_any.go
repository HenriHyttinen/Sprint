package sprint

import
	"strings"

func ConvertAnyToAny(nbr, baseFrom, baseTo string) string {
    // Convert nbr from baseFrom to base 10
    baseFromValue := convertToBase10(nbr, baseFrom)

    // Convert baseFromValue to baseTo
    result := convertFromBase10(baseFromValue, baseTo)

    return result
}

func convertToBase10(nbr, baseFrom string) int64 {
    var result int64
    baseFromMap := "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
    base := int64(len(baseFrom))

    for _, digit := range nbr {
        index := strings.Index(baseFromMap, string(digit))
        result = result*base + int64(index)
    }

    return result
}

func convertFromBase10(nbr int64, baseTo string) string {
    var result strings.Builder
    base := int64(len(baseTo))

    for nbr > 0 {
        remainder := nbr % base
        result.WriteByte(baseTo[remainder])
        nbr /= base
    }

    // Since we obtained the digits in reverse order, we need to reverse the result
    return reverseString(result.String())
}

func reverseString(s string) string {
    runes := []rune(s)
    for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
        runes[i], runes[j] = runes[j], runes[i]
    }
    return string(runes)
}
