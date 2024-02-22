package sprint

import "strings"

func ConvertAnyToAny(nbr, baseFrom, baseTo string) string {
    // Convert the number to base 10 first
    decimal := ConvertToDecimal(nbr, baseFrom)

    // Then convert the decimal number to the desired base
    result := ConvertFromDecimal(decimal, baseTo)

    return result
}

func ConvertToDecimal(nbr, baseFrom string) int {
    decimal := 0
    baseFromLen := len(baseFrom)
    for _, digit := range nbr {
        decimal *= baseFromLen
        decimal += strings.IndexRune(baseFrom, digit)
    }
    return decimal
}

func ConvertFromDecimal(decimal int, baseTo string) string {
    if decimal == 0 {
        return string(baseTo[0]) // If decimal is 0, return the first character of baseTo
    }

    isNegative := decimal < 0
    if isNegative {
        decimal = -decimal // Make decimal positive for easier manipulation
    }

    result := ""
    radix := len(baseTo)

    for decimal != 0 {
        remainder := decimal % radix
        result = string(baseTo[remainder]) + result
        decimal /= radix
    }

    if isNegative {
        result = "-" + result
    }

    return result
}