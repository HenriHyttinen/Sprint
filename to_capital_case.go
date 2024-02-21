package sprint

func ToCapitalCase(s string) string {
	if s == "" {
		return ""
	}
	var result string
	if s[0] >= 'a' && s[0] <= 'z' {
		result += string(int(s[0]) - 32)
	} else {
		result += string(s[0])
	}

	for i := 1; i < len(s); i++ {

		if s[i-1] >= 'a' && s[i-1] <= 'z' || s[i-1] >= 'A' && s[i-1] <= 'Z' || s[i-1] >= '0' && s[i-1] <= '9' {
			if s[i] >= 'A' && s[i] <= 'Z' {
				result += string(int(s[i]) + 32)
			} else {
				result += string(int(s[i]))
			}
		} else {
			if s[i] >= 'a' && s[i] <= 'z' {
				result += string(int(s[i]) - 32)
			} else {
				result += string(s[i])
			}
		}

	}
	return result
}
