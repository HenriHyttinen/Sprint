package sprint

func IsNumeric(s string) bool {
    var isnumber bool

    for i := 0; i <= len(s)-1; i++ {

        if rune(s[i]) < '0' || rune(s[i]) > '9' {
            isnumber = false
            return isnumber
        } else {
            isnumber = true
        }
    }
    return isnumber
}