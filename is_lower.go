package sprint

func IsLower(s string) bool {
    var islower bool = true

    for i := 0; i < len(s); i++ {
        runesi := rune(s[i])
        if runesi < 'a' || runesi > 'z' {
            islower = false
            break
        }
    }
    return islower
}