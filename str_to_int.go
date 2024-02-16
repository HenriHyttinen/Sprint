package sprint

func StrToInt(s string) int {
    var result int
    var sign int = 1
    var i int

    for i < len(s) && s[i] == ' ' {
        i++
    }

    if i < len(s) && (s[i] == '+' || s[i] == '-') {
        if s[i] == '-' {
            sign = -1
        }
        i++
    }

    for ; i < len(s); i++ {
        if s[i] < '0' || s[i] > '9' {
            return 0
        }
        result = result*10 + int(s[i]-'0')
    }

    return result * sign
}