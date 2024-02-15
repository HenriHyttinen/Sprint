package sprint

func AlphaNumber(n int) string {
    var result string

    if n < 0 {
        result += "-"
        n = -n
    }

    if n == 0 {
        return "a"
    }

    for n > 0 {
        digit := n % 10
        char := 'a' + digit
        result = string(rune(char)) + result
        n /= 10
    }

    return result
}