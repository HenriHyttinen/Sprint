package sprint

func IsLower(s string) bool {
    var islower bool

    for i := 0; i <= len(s)-1; i++ {
        runesi := rune(s[i])
        if runesi < 'a' || runesi > 'z' {
            islower = false
        } else {
            islower = true
        }
    }
    return islower
}