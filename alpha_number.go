package sprint

func AlphaNumber(n int) string {
    var result string

    if n < 0 {
        result += "-"
        n = -n 
    }

    for n > 0 {
        digit := n % 10
        char := 'a' + digit
        result = string(rune(char)) + result
        n /= 10 
    }

    if len(result) == 0 {
        result = "a"
    }

    return result
}