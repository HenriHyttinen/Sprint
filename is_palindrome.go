package sprint

func IsPalindrome(s string) bool {
    s = toLower(s)

    i := 0
    j := len(s) - 1

    for i < j {
        for !isAlphanumeric(s[i]) && i < j {
            i++
        }
        for !isAlphanumeric(s[j]) && i < j {
            j--
        }

        if s[i] != s[j] {
            return false
        }

        i++
        j--
    }

    return true
}

func toLower(s string) string {
    var lower string
    for _, c := range s {
        if c >= 'A' && c <= 'Z' {
            lower += string(c + 32)
        } else {
            lower += string(c)
        }
    }
    return lower
}

func isAlphanumeric(c byte) bool {
    return (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
}