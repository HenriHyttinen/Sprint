package sprint

func ToUpperCase(s string) string {
	result := ""
	for i := 0; i <= len(s)-1; i++ {
		if rune(s[i]) >= 'a' && rune(s[i]) <= 'z' {
			result += string(rune(s[i] - 32))
		} else {
			result += string(rune(s[i]))
		}
	}

	return result
}
