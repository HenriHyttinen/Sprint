package sprint

func SimpleStrToInt(s string) int {
    var num int

    for _, char := range s {
        if char < '0' || char > '9' {
            return 0
        }
        num = num*10 + int(char-'0')
    }

    return num
}